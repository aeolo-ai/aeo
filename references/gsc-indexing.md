# GSC Indexing — Browser Automation

Google Search Console에서 "색인 생성 요청"을 자동화한다. CLI가 아닌 **브라우저 자동화**로 동작한다. AEO Lite 데스크톱 앱에서는 내장 브라우저로 같은 순서를 진행하고, 아래의 도구 이름은 Claude in Chrome 기준이다.

## Prerequisites

이 커맨드는 다른 aeo 커맨드와 달리 **브라우저 환경**이 필요하다. 실행 전 아래 3가지를 순서대로 확인한다.

### 1. 브라우저 확인

AEO Lite 데스크톱 앱이면 내장 브라우저가 있으므로 2로 간다. 그 밖에는 `tabs_context_mcp`를 호출한다.

- **성공** → 브라우저 연결됨, 다음 단계로
- **실패 / tool not found** → 브라우저 없이 되는 일을 먼저 한다: 3의 1번 명령으로 연결된 상태를 읽고 `aeo seo sitemap submit`으로 사이트맵을 제출한다. 그다음 남은 색인 요청에는 브라우저가 필요하다고 안내한다:

```
페이지별 색인 요청은 브라우저가 필요합니다. 아래 중 하나를 준비하시면 제가 이어서 진행하겠습니다.
1. AEO Lite 데스크톱 앱
2. Chrome 브라우저와 "Claude in Chrome" 확장 프로그램
```

### 2. GSC 탭 확인

`tabs_context_mcp` 결과에서 `search.google.com/search-console` URL을 포함하는 탭을 찾는다.

| 상태 | 처리 |
|------|------|
| GSC 드릴다운 페이지 열려있음 | Phase 1로 진행 |
| GSC 열려있지만 다른 페이지 | 드릴다운으로 네비게이트 |
| GSC 탭 없음 | 지금 작업 중인 브랜드의 도메인으로 새 탭 생성. 여러 사이트 중 어느 것인지 모를 때만 물어본다 |

### 3. GSC 접근 확인

유저에게 「서치 콘솔에서 확인해서 알려 주세요」라고 하지 않는다. 대부분은 열어 본 적이 없고 누가 권한을 가졌는지도 모른다. 아래 순서로 직접 확인하고, 앞 단계에서 답이 안 나올 때만 다음으로 간다.

1. **이미 연결된 것부터 읽는다.** `aeo seo sitemap get`, `aeo seo indexing list`, `aeo traffic search-console get`. 여기서 답이 나오면 브라우저를 열지 않는다.
2. **로그인 화면이 나오면** 그 탭에서 한 번만 로그인해 달라고 하고, 로그인되면 멈춘 곳부터 이어서 진행한다. 비밀번호를 채팅으로 받지 않는다.
3. **로그인한 계정에 이 사이트가 없으면** 권한은 팀원이나 사이트를 만든 업체에 있을 가능성이 크다. 그 사람의 이메일을 묻고, 유저가 승인하면 `aeo team member invite --email <email> --role editor`로 초대한다. 초대받은 사람은 Google 계정을 한 번 연결하면 된다.
4. **아무도 권한이 없거나 모르면** 서치 콘솔에서 속성을 추가한다. Google이 주는 소유권 확인 줄을 연결된 사이트나 도메인 설정에 직접 넣고, 넣을 수 없으면 그 줄과 넣을 자리를 적은 글을 담당자에게 보낼 수 있게 써 준다. 확인을 마치면 사이트맵을 제출하고 다시 읽는다.

초대, 속성 추가, 사이트나 도메인 설정 변경, 제출은 각각 유저 승인을 받은 뒤 실행한다. 네이버 서치어드바이저와 Bing 웹마스터 도구도 같은 순서다.

---

## Workflow

### Phase 1: URL 목록 추출

GSC 드릴다운 페이지 URL 패턴:
```
https://search.google.com/search-console/index/drilldown?resource_id=sc-domain%3A<domain>&item_key=CAMYFiAC
```

Known `item_key` 값:
- `CAMYFiAC` = "발견됨 - 현재 색인이 생성되지 않음" (Discovered - currently not indexed)
- 다른 색인 상태를 처리하려면 유저가 해당 드릴다운으로 이동하게 하거나 대상 상태를 먼저 확인한다.

**JavaScript로 URL 추출** (접근성 트리는 긴 URL을 잘라먹으므로 DOM에서 직접 추출):

```javascript
// javascript_tool로 실행
const allEls = document.querySelectorAll('*');
const urls = [];
for (const el of allEls) {
  if (el.children.length === 0 || el.childNodes[0]?.nodeType === 3) {
    const text = el.textContent.trim();
    if (text.startsWith('https://') && text.length > 30 && !text.includes('sitemap') && !urls.includes(text)) {
      urls.push(text);
    }
  }
}
JSON.stringify(urls);
```

접근성 트리는 긴 URL slug를 잘라낼 수 있지만 DOM의 `textContent`에는 전체 URL이 남으므로, URL 목록은 위 방식으로 추출한다. `/blogs/`가 아닌 사이트라면 현재 GSC property의 도메인으로 `startsWith` 조건을 조정한다.

**페이지네이션 확인**: "총 N행 중 1~10"이 보이면 "페이지당 행 수"를 100+로 변경하거나 모든 페이지를 순회한 후 추출.

**URL 목록을 유저에게 확인받은 후** Phase 2로 진행한다 (CUD Rule 적용).

### Phase 2: 개별 색인 요청

각 URL에 대해 아래 사이클 반복:

#### Step 1 — 검색창에 URL 입력

```
read_page(filter: "interactive")  # combobox ref 찾기 (라벨: "<domain>에 있는 모든 URL 검사")
form_input(ref: "<combobox_ref>", value: "<full_url>")
key(Return)
wait(5s)
```

`triple_click` + `type`은 페이지 전체를 선택할 수 있어 불안정하므로 `form_input`을 우선한다. 입력 후 드롭다운이 나타나고 네비게이트하지 않으면 screenshot으로 확인한 뒤 URL suggestion 항목을 클릭한다.

#### Step 2 — "색인 생성 요청" 클릭

```
screenshot()   # 페이지 로드 확인
read_page(filter: "interactive")  # "색인 생성 요청" 버튼 ref 찾기
click("<button_ref>")
```

페이지 상태별 처리:

| 상태 | 표시 | 행동 |
|------|------|------|
| URL이 Google에 등록되어 있지 않음 | 미등록 | "색인 생성 요청" 클릭 |
| URL이 Google에 등록되어 있음 | 이미 색인됨 (녹색) | "색인 생성 요청" 클릭 (재요청) |
| Google에는 아직 알려지지 않은 URL | 완전 미등록 | "색인 생성 요청" 클릭 |

#### Step 3 — 색인 테스트 대기

"실제 URL의 색인을 생성할 수 있는지 테스트 중" 다이얼로그가 나타난다. 1-2분 소요.

```
wait(10s) × 6-7회
screenshot()  # 결과 확인
```

결과:

| 결과 | 기록 |
|------|------|
| 색인 생성 요청됨 (녹색 배너) | 성공 |
| 색인 생성 요청이 거부됨 (빨간/주황 배너) | 거부됨 |
| 다시 요청 표시 | 성공 (재요청) |

#### Step 4 — 닫기 후 다음 URL

```
click("닫기")
# → Step 1로 돌아가 다음 URL 처리
```

### Phase 3: 결과 리포트

```markdown
## GSC 색인 요청 결과 — {domain}

| # | URL (slug) | 상태 | 결과 |
|---|-----------|------|------|
| 1 | /beyond-the-beach... | 미등록 | 성공 |
| 2 | /some-article... | 이미 색인됨 | 성공 |
| 3 | /problem-url... | 미등록 | 거부됨 |

**합계**: N개 성공, N개 거부됨, N개 이미 색인됨
```

거부된 URL이 있으면 점검 사항 안내:
- 페이지 존재 여부 (404?)
- sitemap 포함 여부
- robots.txt 차단 여부

---

## Troubleshooting

| 문제 | 해결 |
|------|------|
| Chrome 확장 연결 끊김 | 5초 대기 후 재시도 — 보통 자동 복구됨 |
| 검색창 입력 후 네비게이트 안 됨 | combobox 클릭 → form_input → Return 순서로 재시도 |
| "색인 생성 요청" 버튼 클릭 안 됨 | read_page(filter: "interactive")로 정확한 ref 찾아서 ref로 클릭 |
| 페이지당 10개만 표시 | "페이지당 행 수" 드롭다운에서 100+ 선택 후 재추출 |

## Rate Limits

- **Google Search Console 수동 색인 요청(UI 전용):** Google에는 일반 URL 대상 개별 색인 요청 API가 없습니다(Google Indexing API는 공식적으로 **`JobPosting` / `BroadcastEvent` 구조화 마크업 페이지 전용**). GSC 웹 UI 「색인 생성 요청」의 실질 일일 한도는 보통 **속성당 하루 ~10건(10 URLs/property/day)** 수준입니다(구 자료의 ~200건/일 표기는 오기). 한도 도달 시 수익성·비교 핵심 페이지 우선순위로 큐잉하고 중단 후 유저에게 안내하세요.
- **IndexNow 분리 원칙:** **Google은 IndexNow를 무시합니다.** `indexnow` 제출은 Bing·Naver·Yandex(및 Bing 계열 AI 검색) 발견용이므로 Google 색인 요청을 대체하지 못합니다.
- **사이트맵 역할:** 사이트맵 제출(`sitemap.xml`)은 전체 URL 발견과 상태 모니터링용이며, 수동 우선 색인 요청과 별개 레인으로 병행합니다.
