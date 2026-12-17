# Gin Starter

Go와 Gin으로 만든 로컬 JSON API 템플릿입니다. SR 등록·조회 예제로 라우팅, 입력 검증, 서비스 호출, 응답 처리 흐름을 확인할 수 있습니다.

## 실행하기

Go 1.25.0 이상이 필요합니다. 프로젝트 루트에서 아래 명령을 실행하세요. 처음 실행할 때 Go가 모듈을 내려받습니다.

```sh
go run .
```

기본 주소는 `http://127.0.0.1:8080`입니다. 새 터미널에서 아래 순서로 호출하세요.

```sh
curl -i http://127.0.0.1:8080/api/health

curl -i -X POST http://127.0.0.1:8080/api/sr \
  -H 'Content-Type: application/json' \
  -d '{"title":"정기예금 조회 화면 개선","body":"목록에 만기일을 표시해 주세요."}'

curl -i http://127.0.0.1:8080/api/sr/1
```

처음 등록한 SR의 ID는 `"1"`입니다. 이후에는 등록 응답의 `id` 또는 `Location` 헤더에 있는 경로로 조회하세요.

```json
{
  "id": "1",
  "title": "정기예금 조회 화면 개선",
  "body": "목록에 만기일을 표시해 주세요.",
  "status": "등록"
}
```

**저장 범위**  
SR은 프로세스 메모리에만 보관합니다. 서버를 다시 시작하면 데이터와 ID가 초기화됩니다. 인증과 저장 용량 관리가 없는 로컬 예제이므로 가상 데이터로 테스트하세요.

## API 규칙

| 메서드 | 경로 | 성공 응답 |
| --- | --- | --- |
| GET | `/api/health` | 200, 서버 상태 |
| POST | `/api/sr` | 201, 생성한 SR과 `Location` 헤더 |
| GET | `/api/sr/:id` | 200, 해당 ID로 등록한 SR |

- 등록 요청은 최대 1 MiB의 `application/json` 객체 한 개를 받습니다. `title`과 `body` 외의 필드는 거부합니다.
- 두 값 모두 앞뒤 공백을 제거합니다. 제목은 1~200자, 본문은 1자 이상이어야 합니다.
- 입력 오류는 400, 없는 경로나 SR은 404, 지원하지 않는 메서드는 405, 요청 크기 초과는 413, 지원하지 않는 콘텐츠 유형은 415로 응답합니다.
- 예외 발생 시 응답을 시작하기 전이라면 500을 반환합니다. 요청 로그에는 요청 ID, 메서드, 경로 패턴, 상태 코드, 처리 시간을 남깁니다. 응답의 `X-Request-ID`로 로그를 찾을 수 있습니다.

등록되지 않은 ID를 조회하면 HTTP 404와 다음 JSON을 반환합니다.

```json
{"error":{"code":"SR_NOT_FOUND","message":"SR을 찾을 수 없습니다."}}
```

## 로컬 설정

| 환경변수 | 기본값 | 설명 |
| --- | --- | --- |
| `HTTP_ADDR` | `127.0.0.1:8080` | 서버가 수신할 IP와 포트 |
| `GIN_MODE` | `release` | `debug`로 설정하면 시작할 때 라우트 목록 출력 |

```sh
HTTP_ADDR=127.0.0.1:8090 GIN_MODE=debug go run .
```

쉘에서 환경변수를 전달합니다. `.env` 자동 로딩은 사용하지 않습니다. Ctrl+C 또는 SIGTERM을 받으면 진행 중인 요청이 끝날 때까지 최대 10초 기다립니다.

## 개발 명령

Go 명령만으로 실행하고 테스트할 수 있습니다. Make를 사용하면 아래 명령도 사용할 수 있습니다.

| 명령 | 동작 |
| --- | --- |
| `make run` / `make dev` | 기본 모드 실행 / Gin 디버그 모드 실행 |
| `make check` | `go vet`, 테스트, 모듈 파일 정리 필요 여부 검사 |
| `make race` | 동시 접근 시 데이터 경합 검사. macOS에서는 C 컴파일러 필요 |
| `make build` | 실행 파일 `bin/server` 생성 |
| `make fmt` / `make tidy` | 소스 포맷 / 모듈 파일 정리 |

VS Code에서는 프로젝트 폴더를 열고 Go 확장과 Delve를 설치한 뒤 F5로 `Gin API` 실행 구성을 시작하세요. 코드 변경 후 서버를 다시 시작해야 합니다.

## 구조와 확장

| 파일 | 담당 |
| --- | --- |
| `main.go` | 환경변수, JSON 로그, HTTP 타임아웃, 서버 시작·종료 |
| `internal/httpapi/router.go` | 라우트 등록과 공통 오류 응답 |
| `internal/httpapi/middleware.go` | 요청 ID, 접근 로그, 패닉 복구 |
| `internal/httpapi/sr.go` | SR의 HTTP 요청 해석과 응답 변환 |
| `internal/sr/service.go` | 입력값 검증, ID 발급, 메모리 저장·조회 |
| `*_test.go` | HTTP 응답과 동시성 테스트 |

새 기능은 `internal/<기능명>`에 업무 로직을 만들고 `internal/httpapi`에 핸들러를 추가한 뒤 `router.go`에서 경로를 연결하면 됩니다. 다른 프로젝트로 복사할 때는 `go.mod`의 모듈명과 Go 코드의 `example.com/gin-starter` import 경로를 함께 바꾸세요.

### 의존성

직접 사용하는 외부 모듈은 `github.com/gin-gonic/gin v1.12.0` 하나입니다. 로그, 환경변수, JSON 처리, 테스트는 Go 표준 라이브러리를 사용합니다.

`go.mod`의 `// indirect` 항목은 Gin을 통해 들어온 모듈입니다. Makefile과 VS Code에서는 `nomsgpack` 빌드 태그를 사용해 MessagePack 코덱을 빌드 대상에서 제외합니다. `go run .`은 Gin 기본 기능을 포함하며 예제의 JSON API는 동일하게 동작합니다. 두 방식 모두 `go.mod`와 `go.sum`을 함께 관리하세요.
