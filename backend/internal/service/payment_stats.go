package service

import (
	"context"
	"encoding/json"
	"log/slog"
	"sort"
	"strconv"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymentauditlog"
	"github.com/Wei-Shaw/sub2api/ent/paymentorder"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/shopspring/decimal"
)

// --- Dashboard & Analytics ---

func (s *PaymentService) GetDashboardStats(ctx context.Context, days int) (*DashboardStats, error) {
	if days <= 0 {
		days = 30
	}
	since, todayStart := paymentDashboardDates(time.Now(), days)

	paidStatuses := []string{OrderStatusCompleted, OrderStatusPaid, OrderStatusRecharging}

	orders, err := s.entClient.PaymentOrder.Query().
		Where(
			paymentorder.StatusIn(paidStatuses...),
			paymentorder.PaidAtGTE(since),
			paymentorder.PaidAtLT(todayStart.AddDate(0, 0, 1)),
		).
		All(ctx)
	if err != nil {
		return nil, err
	}

	st := &DashboardStats{}
	computeBasicStats(st, orders, todayStart)

	st.PendingOrders, err = s.entClient.PaymentOrder.Query().
		Where(paymentorder.StatusEQ(OrderStatusPending)).
		Count(ctx)
	if err != nil {
		return nil, err
	}

	st.DailySeries = buildDailySeries(orders, since, days)
	st.PaymentMethods = buildMethodDistribution(orders)
	st.TopUsers = buildTopUsers(orders)

	return st, nil
}

// The query and chart cover the same local calendar days, including today.
func paymentDashboardDates(now time.Time, days int) (since, todayStart time.Time) {
	todayStart = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return todayStart.AddDate(0, 0, 1-days), todayStart
}

// Aggregate before rounding so that currency-specific precision applies only at the API boundary.
type paymentTotals map[string]decimal.Decimal

func (totals paymentTotals) add(o *dbent.PaymentOrder) string {
	currency := PaymentOrderCurrency(o)
	totals[currency] = totals[currency].Add(decimal.NewFromFloat(o.PayAmount))
	return currency
}

func (totals paymentTotals) amounts() CurrencyAmounts {
	amounts := make(CurrencyAmounts, len(totals))
	for currency, amount := range totals {
		amounts[currency] = amount.Round(int32(payment.CurrencyMaxFractionDigits(currency))).InexactFloat64()
	}
	return amounts
}

func computeBasicStats(st *DashboardStats, orders []*dbent.PaymentOrder, todayStart time.Time) {
	total, today := make(paymentTotals), make(paymentTotals)
	st.AvgAmount = make(CurrencyAmounts)
	currencyCounts := make(map[string]int)
	var todayCount int
	for _, o := range orders {
		currency := total.add(o)
		currencyCounts[currency]++
		if o.PaidAt != nil && !o.PaidAt.Before(todayStart) {
			today[currency] = today[currency].Add(decimal.NewFromFloat(o.PayAmount))
			todayCount++
		}
	}
	st.TotalCount = len(orders)
	st.TodayCount = todayCount
	st.TotalAmount = total.amounts()
	st.TodayAmount = today.amounts()
	for currency, amount := range total {
		count := decimal.NewFromInt(int64(currencyCounts[currency]))
		st.AvgAmount[currency] = amount.DivRound(count, int32(payment.CurrencyMaxFractionDigits(currency))).InexactFloat64()
	}
}

type paymentBreakdown struct {
	amounts paymentTotals
	count   int
}

func (b *paymentBreakdown) add(o *dbent.PaymentOrder) {
	if b.amounts == nil {
		b.amounts = make(paymentTotals)
	}
	b.amounts.add(o)
	b.count++
}

func buildDailySeries(orders []*dbent.PaymentOrder, since time.Time, days int) []DailyStats {
	dailyMap := make(map[string]*paymentBreakdown)
	for _, o := range orders {
		if o.PaidAt == nil {
			continue
		}
		date := o.PaidAt.In(since.Location()).Format(time.DateOnly)
		ds, ok := dailyMap[date]
		if !ok {
			ds = &paymentBreakdown{}
			dailyMap[date] = ds
		}
		ds.add(o)
	}
	series := make([]DailyStats, 0, days)
	for i := 0; i < days; i++ {
		date := since.AddDate(0, 0, i).Format(time.DateOnly)
		if ds, ok := dailyMap[date]; ok {
			series = append(series, DailyStats{Date: date, Amount: ds.amounts.amounts(), Count: ds.count})
		} else {
			series = append(series, DailyStats{Date: date, Amount: make(CurrencyAmounts)})
		}
	}
	return series
}

func buildMethodDistribution(orders []*dbent.PaymentOrder) []PaymentMethodStat {
	methodMap := make(map[string]*paymentBreakdown)
	for _, o := range orders {
		ms, ok := methodMap[o.PaymentType]
		if !ok {
			ms = &paymentBreakdown{}
			methodMap[o.PaymentType] = ms
		}
		ms.add(o)
	}
	methods := make([]PaymentMethodStat, 0, len(methodMap))
	for method, ms := range methodMap {
		methods = append(methods, PaymentMethodStat{Type: method, Amount: ms.amounts.amounts(), Count: ms.count})
	}
	sort.Slice(methods, func(i, j int) bool {
		return methods[i].Type < methods[j].Type
	})
	return methods
}

func buildTopUsers(orders []*dbent.PaymentOrder) TopUsersByCurrency {
	type userTotal struct {
		email  string
		amount decimal.Decimal
	}
	userMap := make(map[string]map[int64]*userTotal)
	for _, o := range orders {
		currency := PaymentOrderCurrency(o)
		users, ok := userMap[currency]
		if !ok {
			users = make(map[int64]*userTotal)
			userMap[currency] = users
		}
		us, ok := users[o.UserID]
		if !ok {
			us = &userTotal{email: o.UserEmail}
			users[o.UserID] = us
		}
		us.amount = us.amount.Add(decimal.NewFromFloat(o.PayAmount))
	}
	result := make(TopUsersByCurrency, len(userMap))
	for currency, users := range userMap {
		userList := make([]TopUserStat, 0, len(users))
		precision := int32(payment.CurrencyMaxFractionDigits(currency))
		for id, us := range users {
			userList = append(userList, TopUserStat{UserID: id, Email: us.email, Amount: us.amount.Round(precision).InexactFloat64()})
		}
		sort.Slice(userList, func(i, j int) bool {
			if userList[i].Amount == userList[j].Amount {
				return userList[i].UserID < userList[j].UserID
			}
			return userList[i].Amount > userList[j].Amount
		})
		limit := topUsersLimit
		if len(userList) < limit {
			limit = len(userList)
		}
		result[currency] = append([]TopUserStat(nil), userList[:limit]...)
	}
	return result
}

// --- Audit Logs ---

func (s *PaymentService) writeAuditLog(ctx context.Context, oid int64, action, op string, detail map[string]any) {
	dj, _ := json.Marshal(detail)
	_, err := s.entClient.PaymentAuditLog.Create().SetOrderID(strconv.FormatInt(oid, 10)).SetAction(action).SetDetail(string(dj)).SetOperator(op).Save(ctx)
	if err != nil {
		slog.Error("audit log failed", "orderID", oid, "action", action, "error", err)
	}
}

func (s *PaymentService) GetOrderAuditLogs(ctx context.Context, oid int64) ([]*dbent.PaymentAuditLog, error) {
	return s.entClient.PaymentAuditLog.Query().Where(paymentauditlog.OrderIDEQ(strconv.FormatInt(oid, 10))).Order(paymentauditlog.ByCreatedAt()).All(ctx)
}
