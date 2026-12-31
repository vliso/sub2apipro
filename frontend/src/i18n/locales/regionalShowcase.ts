// Columns follow regional.ts: ja, ko, de, ru, vi.
export const regionalShowcase: Record<string, [string, string, string, string, string]> = {
  'portal.showcase.sectionLabel': ['主な機能', '주요 기능', 'Funktionen', 'Возможности', 'Tính năng chính'],
  'portal.showcase.sectionTitle': [
    '本番運用のためのシンプルなゲートウェイ',
    '운영 환경을 위한 간결한 게이트웨이',
    'Ein schlankes Gateway für den Produktivbetrieb',
    'Простой шлюз для рабочих систем',
    'Cổng API tinh gọn cho môi trường vận hành thực tế'
  ],
  'portal.showcase.tabs.quickstart': ['クイックスタート', '빠른 연동', 'Schnellstart', 'Подключение', 'Kết nối nhanh'],
  'portal.showcase.tabs.billing': ['使用量と請求', '사용량 및 청구', 'Verbrauch und Kosten', 'Расходы и оплата', 'Sử dụng và tính phí'],
  'portal.showcase.tabs.routing': ['高可用性ルーティング', '고가용성 라우팅', 'Ausfallsicheres Routing', 'Надёжная маршрутизация', 'Định tuyến dự phòng'],
  'portal.showcase.tabs.comparison': ['サービス比較', '서비스 비교', 'Vergleich', 'Сравнение', 'So sánh'],
  'portal.showcase.codeHint': [
    'ベース URL と API キーを差し替えるだけで、アプリのコードを変更せずに移行できます。',
    '기본 URL과 API 키만 바꾸면 애플리케이션 코드 수정 없이 이전할 수 있습니다.',
    'Für den Umstieg genügt es, die Basis-URL und den API-Schlüssel zu ändern. Der Anwendungscode bleibt gleich.',
    'Для перехода замените базовый URL и ключ API. Код приложения менять не нужно.',
    'Chỉ cần thay URL cơ sở và khóa API để chuyển sang cổng mới mà không phải sửa mã ứng dụng.'
  ],
  'portal.showcase.copyCode': ['コードをコピー', '코드 복사', 'Code kopieren', 'Скопировать код', 'Sao chép mã'],
  'portal.showcase.billingCards.tokenMeteringTitle': [
    'リクエストごとのトークン計測',
    '요청별 토큰 집계',
    'Token je Anfrage',
    'Учёт токенов по запросам',
    'Thống kê token theo yêu cầu'
  ],
  'portal.showcase.billingCards.tokenMeteringDesc': [
    '入力、出力、キャッシュ書き込み、キャッシュヒットのトークン数と、適用された単価や倍率を確認できます。',
    '입력, 출력, 캐시 쓰기, 캐시 적중 토큰 수와 적용된 단가 및 배율을 확인할 수 있습니다.',
    'Prüfen Sie die Token für Eingabe, Ausgabe, Cache-Schreibvorgänge und Cache-Treffer samt Preisen und Multiplikatoren.',
    'Для каждого запроса доступны данные о токенах ввода, вывода, записи в кеш и чтения из него, а также о ценах и коэффициентах.',
    'Xem số token đầu vào, đầu ra, ghi vào bộ nhớ đệm và đọc từ bộ nhớ đệm cùng đơn giá và hệ số áp dụng.'
  ],
  'portal.showcase.billingCards.quotaControlTitle': [
    'API キーごとの利用制限',
    'API 키별 한도 설정',
    'Limits pro API-Schlüssel',
    'Лимиты для каждого ключа API',
    'Hạn mức riêng cho từng khóa API'
  ],
  'portal.showcase.billingCards.quotaControlDesc': [
    'API キーごとに利用金額の上限、アクセスできるグループ、毎分のリクエスト上限（RPM）、有効期限を設定できます。',
    'API 키마다 지출 한도, 그룹 권한, 분당 요청 수 제한(RPM), 만료일을 따로 설정할 수 있습니다.',
    'Legen Sie für jeden API-Schlüssel ein Ausgabenlimit, Gruppenrechte, Anfragen pro Minute (RPM) und ein Ablaufdatum fest.',
    'Для каждого ключа API можно задать лимит расходов, доступ к группам, число запросов в минуту (RPM) и срок действия.',
    'Đặt riêng hạn mức chi tiêu, quyền truy cập nhóm, giới hạn số yêu cầu mỗi phút (RPM) và ngày hết hạn cho từng khóa API.'
  ],
  'portal.showcase.billingCards.zeroLockInTitle': [
    '月額固定費の負担を軽減',
    '고정 월 요금 부담 완화',
    'Keine feste Monatsgebühr nötig',
    'Без обязательной абонплаты',
    'Không bắt buộc trả phí cố định hằng tháng'
  ],
  'portal.showcase.billingCards.zeroLockInDesc': [
    '残高からの従量払いとサブスクリプションを選べるので、利用しないサービスの月額費用を抑えられます。',
    '충전 잔액으로 사용한 만큼 결제하거나 구독 요금제를 선택해 쓰지 않는 서비스의 구독료를 줄일 수 있습니다.',
    'Wählen Sie zwischen nutzungsabhängiger Abrechnung per Guthaben und flexiblen Abos. So vermeiden Sie Kosten für ungenutzte Dienste.',
    'Оплачивайте запросы с баланса или выберите подходящую подписку, чтобы не платить за неиспользуемые сервисы.',
    'Chọn trả theo mức sử dụng từ số dư hoặc đăng ký gói linh hoạt để tránh trả phí cho các dịch vụ không dùng.'
  ],
  'portal.showcase.routingCards.multiPoolTitle': [
    '複数アカウントで負荷分散',
    '여러 공급자 계정 간 부하 분산',
    'Lastverteilung auf mehrere Konten',
    'Распределение нагрузки по аккаунтам',
    'Cân bằng tải giữa các tài khoản'
  ],
  'portal.showcase.routingCards.multiPoolDesc': [
    '正常な接続先を自動でまとめてリクエストを分散し、個別アカウントのレート制限による処理の停滞を防ぎます。',
    '정상 상태인 여러 공급자 채널에 요청을 자동으로 분산해 단일 계정의 요청 한도로 인한 병목을 줄입니다.',
    'Das Gateway verteilt Anfragen automatisch auf verfügbare Anbieterkanäle und vermeidet Engpässe durch die Ratenlimits einzelner Konten.',
    'Шлюз автоматически распределяет запросы между исправными каналами провайдеров, чтобы лимит одного аккаунта не замедлял работу.',
    'Cổng tự động phân phối yêu cầu giữa các kênh hoạt động tốt để tránh nghẽn do giới hạn tốc độ của một tài khoản.'
  ],
  'portal.showcase.routingCards.failoverTitle': [
    'ミリ秒単位の自動切り替え',
    '밀리초 단위 자동 장애 조치',
    'Automatischer Wechsel in Millisekunden',
    'Автопереключение за миллисекунды',
    'Tự động chuyển kênh trong vài mili giây'
  ],
  'portal.showcase.routingCards.failoverDesc': [
    '接続先を常時監視し、障害を検知すると対象のノードを一時的に切り離して正常な経路に切り替えます。',
    '상태를 실시간으로 확인하고 일시적인 장애가 있는 노드를 차단해 정상 채널로 요청을 자동 전환합니다.',
    'Laufende Zustandsprüfungen erkennen Störungen. Das Gateway setzt betroffene Knoten vorübergehend aus und leitet Anfragen auf verfügbare Kanäle um.',
    'Шлюз постоянно проверяет состояние узлов. При сбое он временно отключает проблемный узел и переводит запросы на рабочий канал.',
    'Cổng liên tục kiểm tra trạng thái, tạm ngắt các nút gặp sự cố và tự động chuyển yêu cầu sang kênh hoạt động ổn định.'
  ],
  'portal.showcase.routingCards.stickySessionTitle': [
    'プロンプトキャッシュとセッション維持',
    '프롬프트 캐싱과 세션 고정',
    'Prompt-Cache und Sitzungsbindung',
    'Кеш промптов и привязка сессий',
    'Lưu đệm câu lệnh và duy trì phiên'
  ],
  'portal.showcase.routingCards.stickySessionDesc': [
    '複数ターンの会話でも同じ接続先を優先し、キャッシュのヒット率を高めて最初のトークンが届くまでの時間とコストを抑えます。',
    '여러 차례 이어지는 대화에서도 같은 경로를 우선 사용해 캐시 적중률을 높이고 첫 토큰 응답 시간과 반복 호출 비용을 줄입니다.',
    'Bei längeren Dialogen bleibt die Route möglichst gleich. Das erhöht die Cache-Trefferquote und senkt die Zeit bis zum ersten Token sowie die Kosten für Folgeanfragen.',
    'В ходе диалога шлюз старается сохранять маршрут. Это повышает долю попаданий в кеш, ускоряет получение первого токена и снижает стоимость повторных запросов.',
    'Cổng ưu tiên giữ nguyên tuyến cho các lượt hội thoại để tăng tỷ lệ trúng bộ nhớ đệm, rút ngắn thời gian nhận token đầu tiên và giảm chi phí gọi lại.'
  ],

  'portal.faq.sectionLabel': ['よくある質問', '자주 묻는 질문', 'Häufige Fragen', 'Частые вопросы', 'Câu hỏi thường gặp'],
  'portal.faq.sectionTitle': ['接続と料金について', '연동 및 요금 안내', 'Integration und Abrechnung', 'Подключение и оплата', 'Tích hợp và tính phí'],
  'portal.faq.q1': [
    'OpenAI または Anthropic の SDK を使った既存のプロジェクトを移行するには？',
    'OpenAI 또는 Anthropic SDK를 사용하는 기존 프로젝트를 어떻게 이전하나요?',
    'Wie migriere ich ein bestehendes Projekt mit dem OpenAI- oder Anthropic-SDK?',
    'Как перенести проект, в котором уже используется SDK OpenAI или Anthropic?',
    'Làm sao để chuyển dự án đang dùng SDK của OpenAI hoặc Anthropic sang nền tảng này?'
  ],
  'portal.faq.a1': [
    'SDK の base_url にこのゲートウェイの URL を設定し、api_key をコンソールで作成したキーに差し替えてください。既存の呼び出し処理はそのまま使えます。',
    'SDK의 base_url을 이 게이트웨이 주소로 지정하고 api_key를 콘솔에서 만든 키로 바꾸세요. 기존 SDK 호출 코드는 그대로 사용할 수 있습니다.',
    'Setzen Sie base_url im SDK auf die Adresse dieses Gateways und ersetzen Sie api_key durch einen in der Konsole erstellten Schlüssel. Ihre SDK-Aufrufe bleiben unverändert.',
    'Укажите адрес этого шлюза в параметре base_url и замените api_key ключом, созданным в консоли. Вызовы SDK можно оставить без изменений.',
    'Đặt base_url của SDK thành địa chỉ cổng này rồi thay api_key bằng khóa tạo trong Bảng điều khiển. Bạn có thể giữ nguyên các lệnh gọi SDK hiện có.'
  ],
  'portal.faq.q2': [
    'SSE ストリーミング、ツール呼び出し、プロンプトキャッシュに対応していますか？',
    'SSE 스트리밍, 도구 호출, 프롬프트 캐싱을 지원하나요?',
    'Werden SSE-Streaming, Tool-Aufrufe und Prompt-Caching unterstützt?',
    'Поддерживаются ли потоковая передача по SSE, вызов инструментов и кеширование промптов?',
    'Cổng có hỗ trợ truyền dữ liệu theo luồng SSE, gọi công cụ và lưu đệm câu lệnh không?'
  ],
  'portal.faq.a2': [
    'はい。OpenAI Chat/Responses、Anthropic Messages、Gemini の各ネイティブ API をそのまま利用でき、SSE ストリーミング、関数呼び出し、拡張思考、プロンプトキャッシュも維持されます。',
    '네. OpenAI Chat/Responses, Anthropic Messages, Gemini의 기본 API를 그대로 사용하며 SSE 스트리밍, 함수 호출, 확장 사고, 프롬프트 캐싱을 지원합니다.',
    'Ja. Das Gateway unterstützt die nativen Schnittstellen von OpenAI Chat/Responses, Anthropic Messages und Gemini einschließlich SSE-Streaming, Funktionsaufrufen, erweitertem Denken und Prompt-Caching.',
    'Да. Шлюз сохраняет нативные интерфейсы OpenAI Chat/Responses, Anthropic Messages и Gemini, включая потоковую передачу по SSE, вызов функций, расширенное рассуждение и кеширование промптов.',
    'Có. Cổng giữ nguyên các API gốc của OpenAI Chat/Responses, Anthropic Messages và Gemini, bao gồm truyền theo luồng SSE, gọi hàm, suy luận mở rộng và lưu đệm câu lệnh.'
  ],
  'portal.faq.q3': [
    'チームのメンバーや環境ごとに利用金額を制限できますか？',
    '팀원이나 환경별로 지출 한도를 어떻게 설정하나요?',
    'Wie begrenze ich die Kosten pro Teammitglied oder Umgebung?',
    'Как ограничить расходы для каждого участника команды или окружения?',
    'Làm sao để giới hạn chi phí cho từng thành viên hoặc môi trường?'
  ],
  'portal.faq.a3': [
    '「コンソール → API キー」で専用のキーを発行し、米ドル建ての上限額、利用可能なグループ、有効期限を個別に設定します。「使用履歴」でリクエストごとの費用を確認できます。',
    '콘솔 → API 키에서 전용 키를 발급하고 키별로 달러 기준 지출 한도, 허용 그룹, 만료일을 설정하세요. 사용 기록에서 요청별 비용을 확인할 수 있습니다.',
    'Erstellen Sie unter „Konsole → API-Schlüssel“ separate Schlüssel mit einem Limit in US-Dollar, freigegebenen Gruppen und Ablaufdatum. In den Nutzungsprotokollen sehen Sie die Kosten jeder Anfrage.',
    'В разделе «Консоль → Ключи API» создайте отдельные ключи, задайте лимит в долларах США, доступные группы и срок действия. Расходы по каждому запросу видны в журнале запросов.',
    'Vào Bảng điều khiển → Khóa API để tạo khóa riêng, đặt hạn mức bằng USD, giới hạn nhóm được phép dùng và ngày hết hạn. Xem chi phí từng yêu cầu trong Nhật ký sử dụng.'
  ],
  'portal.faq.q4': [
    '429 エラーや接続先の一時的な障害にはどう対応しますか？',
    '429 오류가 발생하거나 공급자 서비스가 불안정하면 어떻게 처리하나요?',
    'Wie reagiert das Gateway auf 429-Fehler oder Störungen beim Anbieter?',
    'Как шлюз обрабатывает ошибку 429 и временные сбои у провайдеров?',
    'Cổng xử lý lỗi 429 hoặc sự cố tạm thời từ nhà cung cấp như thế nào?'
  ],
  'portal.faq.a4': [
    'ヘルスチェックと自動フェイルオーバーにより、レート制限中や障害のあるノードを切り離し、正常な経路に切り替えます。「ステータス」で現在の稼働率を確認できます。',
    '상태 점검과 자동 장애 조치로 요청 제한에 걸리거나 불안정한 노드를 격리하고 정상 채널로 요청을 보냅니다. 상태 페이지에서 실시간 가동률을 확인할 수 있습니다.',
    'Das Gateway prüft die Verfügbarkeit, isoliert überlastete oder gestörte Knoten und leitet Anfragen automatisch an funktionierende Kanäle weiter. Auf der Statusseite sehen Sie die aktuelle Verfügbarkeit.',
    'Шлюз проверяет состояние узлов, изолирует узлы со сбоями или превышенным лимитом запросов и автоматически переключается на доступные каналы. Текущую доступность можно проверить на странице «Статус».',
    'Cổng kiểm tra trạng thái, cô lập các nút bị giới hạn tốc độ hoặc gặp sự cố và tự động chuyển yêu cầu sang kênh hoạt động tốt. Trang Trạng thái hiển thị tỷ lệ sẵn sàng theo thời gian thực.'
  ],

  'home.comparison.title': ['当サービスを選ぶ理由', '이 플랫폼을 선택하는 이유', 'Warum unsere Plattform?', 'Почему выбирают нас?', 'Vì sao nên chọn chúng tôi?'],
  'home.comparison.headers.feature': ['比較項目', '비교 항목', 'Kriterium', 'Критерий', 'Tiêu chí'],
  'home.comparison.headers.official': ['公式サブスクリプション', '공식 구독', 'Anbieter-Abo', 'Подписка у провайдера', 'Gói chính thức'],
  'home.comparison.headers.us': ['当プラットフォーム', '이 플랫폼', 'Unsere Plattform', 'Наша платформа', 'Nền tảng của chúng tôi'],
  'home.comparison.items.pricing.feature': ['料金体系', '결제 방식', 'Abrechnung', 'Оплата', 'Cách tính phí'],
  'home.comparison.items.pricing.official': ['未使用でも月額料金が発生', '미사용 시에도 월 요금 부과', 'Monatsgebühr auch ohne Nutzung', 'Абонплата даже без запросов', 'Trả phí tháng dù không sử dụng'],
  'home.comparison.items.pricing.us': ['使用した分だけお支払い', '사용한 만큼만 결제', 'Nur tatsächliche Nutzung', 'Оплата по факту использования', 'Chỉ trả cho phần đã dùng'],
  'home.comparison.items.models.feature': ['モデル選択', '모델 선택', 'Modellauswahl', 'Выбор моделей', 'Lựa chọn mô hình'],
  'home.comparison.items.models.official': ['単一のプロバイダー', '단일 공급자', 'Nur ein Anbieter', 'Один провайдер', 'Chỉ một nhà cung cấp'],
  'home.comparison.items.models.us': ['複数モデルを自由に切り替え', '여러 모델 간 자유로운 전환', 'Freier Modellwechsel', 'Свободная смена моделей', 'Tự do chuyển đổi mô hình'],
  'home.comparison.items.management.feature': ['アカウント管理', '계정 관리', 'Kontoverwaltung', 'Управление аккаунтами', 'Quản lý tài khoản'],
  'home.comparison.items.management.official': ['サービスごとに個別管理', '서비스마다 개별 관리', 'Jeder Dienst separat', 'Каждый сервис отдельно', 'Quản lý riêng từng dịch vụ'],
  'home.comparison.items.management.us': ['共通キーで一元管理', '키 하나로 통합 관리', 'Ein Schlüssel, eine Übersicht', 'Один ключ, единая панель', 'Một khóa, quản lý tập trung'],
  'home.comparison.items.stability.feature': ['安定性', '안정성', 'Stabilität', 'Стабильность', 'Độ ổn định'],
  'home.comparison.items.stability.official': ['個別アカウントのレート制限', '단일 계정의 요청 한도', 'Ratenlimit eines Kontos', 'Лимиты одного аккаунта', 'Giới hạn của một tài khoản'],
  'home.comparison.items.stability.us': ['複数アカウントを自動切り替え', '여러 계정 간 자동 전환', 'Automatischer Kontowechsel bei Ausfall', 'Автопереключение между аккаунтами', 'Tự động chuyển giữa nhiều tài khoản'],
  'home.comparison.items.control.feature': ['利用制限', '사용량 제어', 'Nutzungskontrolle', 'Контроль расхода', 'Kiểm soát sử dụng'],
  'home.comparison.items.control.official': ['設定不可', '설정 불가', 'Nicht verfügbar', 'Недоступно', 'Không hỗ trợ'],
  'home.comparison.items.control.us': ['上限設定と詳細分析', '한도 설정 및 상세 분석', 'Kontingente und Detailanalysen', 'Лимиты и подробная аналитика', 'Hạn mức và phân tích chi tiết']
}
