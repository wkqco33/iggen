# AGENTS.md — 개발 가이드

이 문서는 이 저장소에서 작업하는 모든 에이전트(및 개발자)가 따라야 하는 규칙입니다.
코드 변경 전에 반드시 읽고 준수하세요.

## 프로젝트 개요

`iggen`은 현재 디렉토리를 스캔해 사용 중인 언어를 감지하고
[gitignore.io API](https://www.toptal.com/developers/gitignore/api/)로 `.gitignore`를 생성하는 Go CLI 도구입니다.

- 언어/툴체인: Go 1.26.3, module `github.com/wkqco33/iggen`
- 진입점: 루트 `main.go` (실행 로직은 `internal/cli`)
- 패키지: `internal/exitcode`, `ignore`, `detect`, `scan`, `paths`, `secret`, `output`,
  `templates`, `gitignoreio`, `ai`, `report`, `cli`, `buildinfo`
- 의존성(Go 모듈): `github.com/wkqco33/wcli` v0.2.3, `github.com/wkqco33/LLM_client_go` v0.2.0
- 빌드: `go build -trimpath -o iggen .` (`task build`)
- 내장 기본 템플릿: `internal/templates/defaults.json` (`//go:embed`)

## 개발 워크플로우 (TDD)

이 프로젝트는 **TDD(테스트 주도 개발)** 방식으로 진행합니다. 순서를 지키세요:

1. **테스트 먼저 작성** — 대상 패키지의 `internal/<pkg>/*_test.go`에 실패하는 테스트를 추가합니다.
2. **테스트 실행** — 실패를 확인합니다.
3. **최소 구현** — 테스트를 통과시키는 최소한의 코드를 작성합니다.
4. **리팩터링** — 중복 제거, 가독성 개선 후 테스트가 여전히 통과하는지 확인합니다.

### 테스트 실행

```bash
go test ./... -race
```

모든 변경은 `go test ./... -race`가 통과해야 합니다. 테스트가 없는 새 기능은 추가하지 마세요.
`task`를 사용하는 경우 `task test`(`go vet ./...` + `go test ./...`), `task test-race`를
실행합니다. CI와 동일하게 `gofmt -l .` 검사와 `go vet ./...`도 통과해야 합니다.

### 테스트 구조

- `internal/cli/*_test.go` — CLI 계약(종료 코드, stdout/stderr 분리, `--json`, 캐시 갱신) E2E
- `internal/detect/*_test.go` — 언어 감지 로직
- `internal/ignore/*_test.go` — 스캐너 공용 제외 규칙
- `internal/output/*_test.go` — 파일 출력/덮어쓰기 정책
- `internal/templates/*_test.go` — 템플릿 저장소(load/save/merge/render)
- `internal/paths/*_test.go` — 사용자 데이터 디렉토리 해석
- `internal/gitignoreio/*_test.go` — API 클라이언트 입력 검증/엔드포인트 파싱
- `internal/scan/*_test.go` — AI 컨텍스트 스캔
- `internal/report/*_test.go` — `--json` 계약과 시크릿 입력
- `internal/secret/*_test.go` — 시크릿 파일/stdin 입력
- `internal/ai/*_test.go` — LLM 응답 파싱
- `internal/buildinfo/*_test.go` — 버전/빌드 정보
- `tools/generate_sbom.py --selftest` — 릴리스 SBOM 생성기 자체 테스트

### 테스트 규칙

- **테스트는 외부 네트워크에 의존하지 않습니다.** HTTP가 필요하면 `net/http/httptest`로
  `127.0.0.1` 루프백 목 서버를 띄우고 `IGGEN_API_BASE_URL`로 연결하세요
  (`internal/cli` 테스트 참고). 테스트 시작 시 실제 API 호출을 막는 로컬 검증을 둡니다.
- 파일시스템을 쓰는 테스트는 `t.TempDir()`를 사용하고 정리하세요.
- 환경변수를 바꾸면 `t.Setenv()`로 격리하고 테스트 끝에서 복구하세요(특히 `IGGEN_API_BASE_URL`).
- 새 기능은 반드시 실패하는 테스트를 먼저 추가하고, 같은 패키지 `*_test.go`에 등록하세요.

## CLI 계약 (변경 시 문서·테스트 동시 수정)

`internal/cli`의 `Run()`이 단일 진입점이며, `main.go`는 호출만 합니다.

- **종료 코드**(`internal/exitcode`): `0` 성공, `1` 일반 오류, `2` 사용법/입력 오류,
  `3` 네트워크 오류, `4` 부분 실패. 새 실패 경로는 매직 넘버 대신 `exitcode` 상수를
  사용하세요.
- **스트림**: 결과는 stdout, 진행/경고/오류는 stderr(`wcli`). 결과를 stdout에 섞지 마세요.
- **프롬프트**: 비TTY·`--no-input`에서는 프롬프트를 띄우지 말고 필요한 플래그를 안내한 뒤
  `2`로 실패합니다. 파괴적 작업은 `-y/--yes`로 비대화형 실행이 가능해야 합니다.
- **시크릿**: 명령줄 플래그로 받지 마세요. 파일(`--ai-api-key-file`)이나 stdin
  (`--ai-api-key-stdin`)을 사용합니다.
- 플래그/서브커맨드 변경은 additive하게 유지하고, 제거할 때는 deprecation 경고를 먼저 넣습니다.
- 종료 코드·플래그·환경변수를 바꾸면 `README.md`(종료 코드 표, 입출력 계약)와
  `CHANGELOG.md`를 같은 커밋에서 갱신하세요.

## 코드 스타일

- 포맷터: `gofmt`
- 정적 검사: `go vet`, (선택) `golangci-lint`

```bash
gofmt -w .
go vet ./...
```

- `task lint`는 `gofmt` 검사와 `go vet ./...`를 실행합니다.
- 주석은 **왜**가 필요한 경우에만 간결하게 씁니다. 단계 번호, 자기 설명, 에이전트 독백,
  변경 이력 서술은 넣지 마세요.
- 오류는 컨텍스트와 함께 감싸고(`fmt.Errorf("...: %w", err)`), 삼키지 마세요.
- 같은 개념은 하나의 철자로 유지하고, 패키지 간 경계는 `internal/*` 인터페이스 대신
  필요한 함수/데이터 스키마로 표현합니다.

## 버전과 릴리스

- 버전의 단일 소스는 `internal/buildinfo/version.go`의 `const Version = "0.5.0"`이며,
  `--version`에 사용됩니다.
- 버전을 올릴 때는 **`internal/buildinfo/version.go`, `CHANGELOG.md`, git 태그**를 모두
  일치시키세요. 릴리스 워크플로우가 불일치 시 실패합니다.
- 릴리스 노트는 [Keep a Changelog](https://keepachangelog.com/) 형식(Added/Changed/Fixed/
  Security)을 따릅니다.
- 릴리스는 CI에서만 수행하며 SHA-256, SPDX SBOM, 빌드 provenance를 첨부합니다.
  SBOM은 `tools/generate_sbom.py`가 `go.sum`에서 의존성 목록(`pkg:golang/<module>@<version>`
  purl)을 만들어 생성하며(`--asset`, `--gosum go.sum`, `--out <asset>.spdx.json`), 바이너리만
  스캔하는 방식(의존성이 드러나지 않음)으로 되돌리지 마세요. `--selftest`를 유지하세요.
- GitHub Actions는 이동하는 태그(`@v4`)가 아니라 **커밋 SHA로 고정**합니다.

## 공급망/재현성

- 의존성은 `go.mod`/`go.sum`으로 고정하며 태그 대신 정확한 모듈 버전을 Pin합니다
  (`github.com/wkqco33/wcli v0.2.3`, `github.com/wkqco33/LLM_client_go v0.2.0`).
- 의존성을 올릴 때는 해당 저장소를 먼저 릴리스·push하고 `go.mod`/`go.sum`을 갱신한 뒤
  전체 테스트(`go test ./... -race`)를 통과시키세요.
- 빌드는 `-trimpath`를 사용하고 `go.mod`의 `replace`는 로컬 개발에만 사용(커밋 금지)합니다.

## 주의사항

- `internal/templates/defaults.json`은 `tools/fetch_defaults.py`로 생성되는 **자동 생성
  파일**입니다. 직접 수정하지 말고 스크립트로 재생성하세요. `//go:embed`로 내장됩니다.
- 생성 순서: **API → 사용자 캐시(`$XDG_DATA_HOME/iggen/templates.json`) → 내장 기본값**.
- API 호출부(`internal/gitignoreio`)는 HTTPS에서 서버 인증서를 시스템 CA 저장소로 검증합니다.
  검증을 비활성화하지 마세요. `http://`는 `IGGEN_API_BASE_URL`을 통한 로컬 테스트에서만
  허용됩니다.
- gitignore.io 목록에는 개별 엔드포인트가 없는 템플릿(예: `php`)이 있어 404가 발생할 수
  있습니다. 이 경우 해당 템플릿은 건너뛰고 경고만 출력합니다(`update`는 종료 코드 4).
- LLM 프로바이더는 `ollama`(기본), `openai`, `azure`, `custom`(OpenAI 호환)을 지원합니다.
  로컬 ONNX 추론은 지원하지 않으며, `--ai-provider onnx`는 unsupported provider로 실패합니다.
- `ppm.json`은 [PACKAGE_GUIDE.md](https://raw.githubusercontent.com/wkqco33/package_manager/refs/heads/master/PACKAGE_GUIDE.md) 규칙을 따릅니다.

## 성능 고려사항

- `internal/detect`의 확장자 맵은 정적 맵으로 두고 핫 경로(파일마다 호출)에서 할당과
  정규화를 최소화하세요. 조회는 대소문자 정규화를 한 번만 수행합니다.
- 내장 템플릿(`defaults.json`)은 `sync.Once`(또는 `init`)로 한 번만 파싱해 재사용합니다.
  반복 호출 시 재파싱하지 마세요.
- `internal/ignore`의 제외 목록은 **정렬을 유지**하고 이진 탐색(`sort.SearchStrings`)을
  사용하세요(`internal/ignore` 테스트가 검증).
- `effective_store()`(사용자 캐시 + 내장 기본값 병합)는 API 실패 시에만 호출되므로 파일 I/O
  비용이 정상 경로에 없습니다.
- AI 컨텍스트 스캔은 제외 규칙을 감지기와 공유하고, 대용량 파일/트리는 샘플링으로 제한합니다.
