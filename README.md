<div align="center">

<img src="./chunsik.png" alt="project image" width="150"/>

# Project Chunsik
한 디코방의 인원들을 위해 열일하는 우리의 춘식이

</div>

## Feature

### 날씨 알리미
1. 매일 아침 주요 날씨 정보를 각 유저별로 안내해 줍니다.
2. 날씨 변동사항이 있으면 안내합니다.
3. 원하는 경우 명령어로 날씨를 조회할 수 있습니다.
이 기능은 기상청의 기상정보를 활용합니다.

## Usage
본 프로젝트는 공개된 디스코드봇이 제공되지 않습니다. 필요한 개인이 본 레포지토리를 fork하여 새 디스코드 봇 계정을 생성한 후 사용하셔야 합니다.

### 1. `.env` 파일 내 필요한 사항들을 작성해주세요. `.env.example`을 참고해 주세요.
기상청 API 키는 [data.go.kr](https://www.data.go.kr/data/15084084/openapi.do)에서 활용신청하여 받으실 수 있습니다.

### 2. `config.json` 내에 필요한 사항들을 작성해 주세요.<br>
본 디스코드 봇이 각 유저가 사는 곳을 찾는 방법은 주소 기반 api나 데이터베이스가 아닌 직접 등록된 역할을 config.json에 등록하는 것입니다. 소형 서버를 타겟으로 만들어진 봇이라 수기로 입력하는 방법을 사용했습니다. 지역 nx, ny의 경우엔 기상청 API 활용가이드의 스프레드시트 파일을 활용하여 확인하실 수 있습니다.

```
go mod download
go run .
```

## LICENSE: AGPL v3
본 프로젝트는 [**AGPL v3(GNU Affero General Public License v3.0)**](./LICENSE)를 따르고 있습니다.
- 사용 및 수정, 재배포 가능
- 상업적 이용 가능
- 수정해서 배포하거나 네트워크 서비스로 제공하는 경우 님도 오픈소스 해야됨
- 원작자의 저작권 표시 및 AGPL v3 유지

※ 위 내용은 라이선스의 요약이며, 실제 법적 조건은 [LICENSE](./LICENSE) 전문을 따릅니다.
