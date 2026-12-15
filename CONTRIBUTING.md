# Contributing

`iggen`에 기여해 주셔서 감사합니다! 아래 가이드를 따라주세요.

## 개발 환경

- Go 1.26.3
- (선택) `task`, `golangci-lint`
- 의존성(`github.com/wkqco33/wcli`, `github.com/wkqco33/LLM_client_go`)은 Go 모듈로
  버전이 고정되어 있어 `go build`/`go test`가 자동으로 내려받습니다(별도 초기화 불필요)

## 작업 절차

1. 이슈를 확인하거나 새 이슈를 만듭니다.
2. 브랜치를 만들고 작업합니다.
3. **TDD** 방식으로 진행합니다: 먼저 실패하는 테스트를 작성하고, 구현 후 통과시킵니다.
   HTTP가 필요한 테스트는 `127.0.0.1` 목 서버를 사용해 외부 네트워크에 의존하지 않게 합니다.
4. 코드 스타일을 맞춥니다:

   ```bash
   gofmt -w .
   go vet ./...
   ```

5. 모든 테스트가 통과하는지 확인합니다:

   ```bash
   go test ./... -race
   ```

6. 포맷·경고·vet 정책을 확인합니다(CI와 동일):

   ```bash
   test -z "$(gofmt -l .)"
   go vet ./...
   ```

7. 사용자에게 보이는 변경(플래그, 종료 코드, 환경변수, 동작)이면 `README.md`와
   `CHANGELOG.md`를 같은 PR에서 갱신합니다.
8. Pull Request를 열고 변경 사항을 설명합니다.

## 커밋 메시지

간결하고 행위 중심으로 작성합니다 (예: `Add detect_languages test`, `Fix timeout handling`).

## 라이선스

이 프로젝트는 [MIT](LICENSE) 라이선스로 배포됩니다. 기여 시 동일 라이선스에 동의하는 것으로 간주합니다.

## 행동 강령

모든 기여자는 [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)를 준수해야 합니다.
