package ver

import "fmt"

// CheckerVersion
// v0.1.0 : 신규 버전
// v0.2.0 :
//   - 상위 클래스 정보 기록 추가
//   - 불필요 error 반환 제거
//   - Repository 처리 상 오류 수정
//
// v0.2.1 : ANTLR4 처리 오류 수정
// v0.3.0 :
//   - eGovFrame 기본 버전 변경 (v4.2 -> v4.3)
//   - 확인이 필요한 중간 추상 클래스 출력
//
// v0.3.1 : Service/Repository에서 interface 제외 처리
// v0.4.0 :
//   - Repository 파일 패턴 추가 (*Repository.java)
//   - Hibernate 점검 시 상위 클래스 필드 확인 추가
//
// v0.4.1 :
//   - CSV Writer 오류 시 에러 조치
//   - 설정 상 EntityManager 필드 클래스 오류 수정
//   - Check List 처리 오류 수정 등
//
// v0.5 :
//   - eGovFrame v5.0 점검 기준 추가
//   - 점검 결과 JSON 저장 옵션 추가
//   - Java grammar 업데이트 (Java 24 지원)
//   - Spring Data JPA 관련 체크 추가
//   - 점검 결과 출력 보완 (Layer별 세부 위반 리스트를 결과 아래로 조정)
//
// v0.6 :
//   - CSV 결과 파일에 @EgovMapper 정보 추가
//   - Annotation 클래스에 대한 Class 이름 미식별 오류 수정 및 점검 조건 처리 추가
//   - Spring Data JPA의 Repository 클래스에 대한 점검 보완 (@Repository 미지정 식별)
//
// v0.7 :
//   - Spring Data JPA의 Repository 클래스에 대한 점검 수정 (@Repository 확인 제외)
//   - MapStruct의 @Mapper 사용 인터페이스에 대한 제외 처리
//
// v0.8 :
//   - inspect 명령에서 Java 소스의 package 선언을 기준으로 지정한 패키지와 하위 패키지만 점검
const CheckerVersion = "v0.8"

// build flags
var (
	BuildTime  string
	GoVersion  string
	CommitHash string
)

func PrintBuildFlags() {
	if BuildTime != "" {
		fmt.Println(" - Build time  :", BuildTime)
	}
	if GoVersion != "" {
		fmt.Println(" - Go version  :", GoVersion)
	}
	if CommitHash != "" {
		fmt.Println(" - Commit hash :", CommitHash)
	}
}
