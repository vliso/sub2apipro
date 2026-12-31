import { regionalWelcome } from './regionalWelcome'
import { regionalPayment } from './regionalPayment'
import { regionalPortal } from './regionalPortal'
import { regionalShowcase } from './regionalShowcase'
import { regionalProfile } from './regionalProfile'

// Key-based translations take priority over generic short phrases.
export const regionalByKey = {
  ...regionalPortal,
  ...regionalProfile,
  ...regionalPayment,
  ...regionalShowcase,
  ...regionalWelcome,
}

// Exact UI phrases only. Keep English for untranslated messages, including variables and markup.
const columns = { ja: 0, ko: 1, de: 2, ru: 3, vi: 4 } as const
const phrases: Record<string, [string, string, string, string, string]> = {
  Home: ['ホーム', '홈', 'Startseite', 'Главная', 'Trang chủ'],
  Console: ['コンソール', '콘솔', 'Konsole', 'Консоль', 'Bảng điều khiển'],
  Dashboard: ['ダッシュボード', '대시보드', 'Übersicht', 'Панель управления', 'Tổng quan'],
  Overview: ['概要', '개요', 'Übersicht', 'Обзор', 'Tổng quan'],
  Models: ['モデル', '모델', 'Modelle', 'Модели', 'Mô hình'],
  'Model Plaza': ['モデル一覧', '모델 목록', 'Modellkatalog', 'Каталог моделей', 'Danh mục mô hình'],
  Quickstart: ['クイックスタート', '빠른 시작', 'Schnellstart', 'Быстрый старт', 'Bắt đầu nhanh'],
  Docs: ['ドキュメント', '문서', 'Dokumentation', 'Документация', 'Tài liệu'],
  Status: ['ステータス', '상태', 'Status', 'Статус', 'Trạng thái'],
  Language: ['言語', '언어', 'Sprache', 'Язык', 'Ngôn ngữ'],
  Theme: ['テーマ', '테마', 'Design', 'Тема', 'Giao diện'],
  'Sign In': ['ログイン', '로그인', 'Anmelden', 'Войти', 'Đăng nhập'],
  'Sign in to {siteName}': ['{siteName} にログイン', '{siteName} 로그인', 'Bei {siteName} anmelden', 'Вход в {siteName}', 'Đăng nhập vào {siteName}'],
  'Welcome back! Sign in to continue': ['ログインして続行してください', '계속하려면 로그인하세요', 'Zum Fortfahren anmelden', 'Войдите, чтобы продолжить', 'Đăng nhập để tiếp tục'],
  'Username or Email': ['ユーザー名またはメールアドレス', '사용자 이름 또는 이메일', 'Benutzername oder E-Mail', 'Имя пользователя или почта', 'Tên người dùng hoặc email'],
  'Enter username or email': ['ユーザー名またはメールアドレスを入力', '사용자 이름 또는 이메일 입력', 'Benutzername oder E-Mail eingeben', 'Введите имя или почту', 'Nhập tên người dùng hoặc email'],
  'Enter your password': ['パスワードを入力', '비밀번호 입력', 'Passwort eingeben', 'Введите пароль', 'Nhập mật khẩu'],
  Email: ['メールアドレス', '이메일', 'E-Mail', 'Электронная почта', 'Email'],
  Password: ['パスワード', '비밀번호', 'Passwort', 'Пароль', 'Mật khẩu'],
  'Forgot password?': ['パスワードをお忘れですか？', '비밀번호를 잊으셨나요?', 'Passwort vergessen?', 'Забыли пароль?', 'Quên mật khẩu?'],
  'Confirm you are human': ['本人確認', '사람인지 확인', 'Menschliche Nutzung bestätigen', 'Подтвердите, что вы человек', 'Xác minh bạn là người'],
  'Create Account': ['アカウント作成', '계정 만들기', 'Konto erstellen', 'Создать аккаунт', 'Tạo tài khoản'],
  'Sign up': ['新規登録', '회원 가입', 'Registrieren', 'Регистрация', 'Đăng ký'],
  Continue: ['続行', '계속', 'Weiter', 'Продолжить', 'Tiếp tục'],
  Logout: ['ログアウト', '로그아웃', 'Abmelden', 'Выйти', 'Đăng xuất'],
  'API Keys': ['API キー', 'API 키', 'API-Schlüssel', 'Ключи API', 'Khóa API'],
  'Batch Images': ['画像の一括生成', '일괄 이미지 생성', 'Bildserien', 'Пакет изображений', 'Tạo ảnh hàng loạt'],
  Usage: ['使用量', '사용량', 'Nutzung', 'Использование', 'Mức sử dụng'],
  'Usage Logs': ['使用履歴', '사용 기록', 'Nutzungsprotokoll', 'Журнал запросов', 'Nhật ký sử dụng'],
  'Available Channels': ['利用可能なチャネル', '사용 가능한 채널', 'Verfügbare Kanäle', 'Доступные каналы', 'Kênh khả dụng'],
  'Channel Status': ['チャネル状態', '채널 상태', 'Kanalstatus', 'Статус каналов', 'Trạng thái kênh'],
  'Channel Pricing': ['チャネル料金', '채널 요금', 'Kanalpreise', 'Тарифы каналов', 'Giá theo kênh'],
  'Channel Monitor': ['チャネル監視', '채널 모니터링', 'Kanalüberwachung', 'Мониторинг каналов', 'Giám sát kênh'],
  Subscriptions: ['サブスクリプション', '구독', 'Abonnements', 'Подписки', 'Gói đăng ký'],
  'My Subscriptions': ['契約中のプラン', '내 구독', 'Meine Abos', 'Мои подписки', 'Gói của tôi'],
  Wallet: ['ウォレット', '지갑', 'Guthaben', 'Кошелёк', 'Ví'],
  Balance: ['残高', '잔액', 'Guthaben', 'Баланс', 'Số dư'],
  Recharge: ['チャージ', '충전', 'Aufladen', 'Пополнить', 'Nạp tiền'],
  'Personal Settings': ['個人設定', '개인 설정', 'Persönliche Einstellungen', 'Личные настройки', 'Cài đặt cá nhân'],
  Profile: ['プロフィール', '프로필', 'Profil', 'Профиль', 'Hồ sơ'],
  Personal: ['個人', '개인', 'Persönlich', 'Личное', 'Cá nhân'],
  Administration: ['管理', '관리', 'Verwaltung', 'Управление', 'Quản trị'],
  'Admin Console': ['管理コンソール', '관리 콘솔', 'Admin-Konsole', 'Панель администратора', 'Quản trị hệ thống'],
  Resources: ['リソース', '리소스', 'Ressourcen', 'Ресурсы', 'Tài nguyên'],
  Commerce: ['販売', '판매', 'Handel', 'Продажи', 'Kinh doanh'],
  'System & Security': ['システムとセキュリティ', '시스템 및 보안', 'System und Sicherheit', 'Система и безопасность', 'Hệ thống và bảo mật'],
  Users: ['ユーザー', '사용자', 'Benutzer', 'Пользователи', 'Người dùng'],
  Groups: ['グループ', '그룹', 'Gruppen', 'Группы', 'Nhóm'],
  Accounts: ['アカウント', '계정', 'Konten', 'Аккаунты', 'Tài khoản'],
  Channels: ['チャネル', '채널', 'Kanäle', 'Каналы', 'Kênh'],
  Proxies: ['プロキシ', '프록시', 'Proxys', 'Прокси', 'Proxy'],
  Settings: ['設定', '설정', 'Einstellungen', 'Настройки', 'Cài đặt'],
  'System Settings': ['システム設定', '시스템 설정', 'Systemeinstellungen', 'Настройки системы', 'Cài đặt hệ thống'],
  Announcements: ['お知らせ', '공지 사항', 'Mitteilungen', 'Объявления', 'Thông báo'],
  Orders: ['注文', '주문', 'Bestellungen', 'Заказы', 'Đơn hàng'],
  'My Orders': ['注文履歴', '내 주문', 'Meine Bestellungen', 'Мои заказы', 'Đơn hàng của tôi'],
  'Redeem Codes': ['引換コード', '교환 코드', 'Gutscheine', 'Коды активации', 'Mã đổi thưởng'],
  'Promo Codes': ['プロモコード', '프로모션 코드', 'Aktionscodes', 'Промокоды', 'Mã khuyến mãi'],
  'Audit Logs': ['監査ログ', '감사 로그', 'Prüfprotokolle', 'Журналы аудита', 'Nhật ký kiểm tra'],
  'Loading...': ['読み込み中…', '불러오는 중…', 'Wird geladen…', 'Загрузка…', 'Đang tải…'],
  Save: ['保存', '저장', 'Speichern', 'Сохранить', 'Lưu'],
  'Save Settings': ['設定を保存', '설정 저장', 'Einstellungen speichern', 'Сохранить настройки', 'Lưu cài đặt'],
  'Saved successfully': ['保存しました', '저장되었습니다', 'Gespeichert', 'Сохранено', 'Đã lưu'],
  Cancel: ['キャンセル', '취소', 'Abbrechen', 'Отмена', 'Hủy'],
  Close: ['閉じる', '닫기', 'Schließen', 'Закрыть', 'Đóng'],
  Confirm: ['確認', '확인', 'Bestätigen', 'Подтвердить', 'Xác nhận'],
  Create: ['作成', '생성', 'Erstellen', 'Создать', 'Tạo'],
  Edit: ['編集', '편집', 'Bearbeiten', 'Изменить', 'Sửa'],
  Delete: ['削除', '삭제', 'Löschen', 'Удалить', 'Xóa'],
  Copy: ['コピー', '복사', 'Kopieren', 'Копировать', 'Sao chép'],
  Search: ['検索', '검색', 'Suchen', 'Поиск', 'Tìm kiếm'],
  Reset: ['リセット', '초기화', 'Zurücksetzen', 'Сбросить', 'Đặt lại'],
  Refresh: ['更新', '새로고침', 'Aktualisieren', 'Обновить', 'Làm mới'],
  All: ['すべて', '전체', 'Alle', 'Все', 'Tất cả'],
  Today: ['今日', '오늘', 'Heute', 'Сегодня', 'Hôm nay'],
  Yesterday: ['昨日', '어제', 'Gestern', 'Вчера', 'Hôm qua'],
  Total: ['合計', '합계', 'Gesamt', 'Всего', 'Tổng cộng'],
  Name: ['名前', '이름', 'Name', 'Название', 'Tên'],
  Actions: ['操作', '작업', 'Aktionen', 'Действия', 'Thao tác'],
  Expand: ['展開', '펼치기', 'Erweitern', 'Развернуть', 'Mở rộng'],
  Collapse: ['折りたたむ', '접기', 'Einklappen', 'Свернуть', 'Thu gọn'],
  'No data': ['データなし', '데이터 없음', 'Keine Daten', 'Нет данных', 'Không có dữ liệu']
}

function mapMessages(
  value: unknown,
  translate: (text: string, key: string) => string,
  path = ''
): unknown {
  if (typeof value === 'string') return translate(value, path)
  if (Array.isArray(value)) {
    return value.map((item, index) => mapMessages(item, translate, `${path}.${index}`))
  }
  if (value && typeof value === 'object') {
    return Object.fromEntries(Object.entries(value).map(([key, child]) => [
      key, mapMessages(child, translate, path ? `${path}.${key}` : key)
    ]))
  }
  return value
}

export async function localizedMessages(code: keyof typeof columns | 'zh-Hant') {
  if (code === 'zh-Hant') {
    const [{ Converter }, { default: zh }] = await Promise.all([import('opencc-js/cn2t'), import('./zh')])
    const convert = Converter({ from: 'cn', to: 'tw' })
    return mapMessages(zh, text => convert(text)) as Record<string, unknown>
  }
  const { default: en } = await import('./en')
  const column = columns[code]
  return mapMessages(en, (text, path) =>
    regionalByKey[path]?.[column] ?? phrases[text]?.[column] ?? text
  ) as Record<string, unknown>
}
