-- Keep 18 integer digits and support three-decimal gateway currencies such as KWD.
-- The credited balance (amount) and refund_amount remain denominated in cents.
ALTER TABLE payment_orders ALTER COLUMN pay_amount TYPE NUMERIC(21,3);
