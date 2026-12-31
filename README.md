# Chat Consultation Backend (KAIST SoC Co-op 사전교육)

채널톡 백엔드 개발 및 서비스 운영(8주) 사전교육 프로젝트입니다. Go 표준 라이브러리(`net/http`) 기반 API 서버에서 시작해 PostgreSQL, HTTP 폴링, Go CLI, Kafka Worker, Prometheus/Grafana, k6 부하 테스트까지 단계적으로 확장합니다.

## 현재 디렉터리 구조

```text
.
├── api/
│   ├── embed.go              # go:embed로 openapi.yaml 내장
│   └── openapi.yaml          # OpenAPI 3.0.3 명세서 (/health, 상담 접수/조회)
├── cmd/
│   └── api/
│       └── main.go           # HTTP 서버 진입점 (graceful shutdown 포함)
├── internal/
│   ├── handler/              # HTTP 핸들러 (health, consultations)
│   ├── httpx/                # JSON 응답/에러/디코딩 및 테넌트 헤더 헬퍼
│   ├── model/                # 도메인 모델 (Consultation, ConsultationStatus)
│   ├── server/               # ServeMux 라우터, 로깅/복구/테넌트 미들웨어, Swagger UI
│   └── store/                # 저장소 인터페이스 및 인메모리 구현체
├── .gitignore
├── go.mod
└── README.md
```

## 1주차 적용 설계 결정 (검토·수정 가능)

1. **고객사 식별 (`X-Company-ID` 헤더)**: `/api/v1/*` 요청은 양의 정수 `X-Company-ID` 헤더를 필수로 받습니다. 인증/JWT 도입 전 단계에서 가장 단순하고 Swagger UI·CLI·k6 어디서든 테넌트 격리 테스트가 직관적입니다.
2. **첫 메시지 (`initial_message` 선택 필드)**: 상담 접수 시 `initial_message`를 생략하거나 `null`로 보낼 수 있습니다. 전달할 경우 공백 전용 문자열은 거부(`400`)하며 최대 2000자로 제한합니다.
3. **타 고객사 리소스 격리 (`404 Not Found`)**: 다른 고객사의 상담 ID를 조회하면 리소스 존재 여부를 노출하지 않도록 `404 Not Found`(`CONSULTATION_NOT_FOUND`)를 반환합니다.
4. **1주차 구현 범위 및 Swagger UI**: 인메모리 저장소 기반 `POST /api/v1/consultations`, `GET /api/v1/consultations/{id}`를 구현하고, `GET /openapi.yaml`과 `GET /swagger/`를 Go 서버에서 직접 서빙합니다.

## 로컬 실행 및 테스트

```powershell
# 서버 실행 (기본 포트 8080, PORT 환경변수로 변경 가능)
go run ./cmd/api

# 브라우저에서 Swagger UI 열기
# http://localhost:8080/swagger/

# 정적 검사 및 테스트
go vet ./...
go test -v ./...
```

### API 요청 예시 (`curl`)

```powershell
# 헬스체크
curl http://localhost:8080/health

# 상담 접수 (첫 메시지 포함)
curl -X POST http://localhost:8080/api/v1/consultations `
  -H "Content-Type: application/json" `
  -H "X-Company-ID: 1" `
  -d '{"customer_id":"cust-1001","initial_message":"결제 영수증 문의"}'

# 상담 단건 조회 (같은 고객사: 200 OK)
curl http://localhost:8080/api/v1/consultations/1 -H "X-Company-ID: 1"

# 상담 단건 조회 (다른 고객사: 404 Not Found)
curl http://localhost:8080/api/v1/consultations/1 -H "X-Company-ID: 2"
```

## 다음 단계
- 현재 설계와 코드 함께 리뷰 및 필요 시 조정
- `feat/week1-server-openapi` 브랜치에 1주차 작업 커밋·푸시 후 `main`으로 PR #1 생성 (`josh-min99/coop-pre-training` 원격 연결 완료)
- 2주차: Docker Compose로 PostgreSQL 실행, `store.ConsultationStore` PostgreSQL 구현체 교체, 메시지 저장 및 HTTP 폴링 API 추가
