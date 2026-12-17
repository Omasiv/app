// Public OAuth client IDs for the device sign-in flow. They are not secrets: the device flow uses
// no client secret. The same values as pressroom's desktop/main.go and mobile/src/config.ts.
// The shell passes them into the Go core when it opens it; core/ never names a client ID
// (pressroom ADR 0010). A missing ID turns that host's sign-in off.
enum SignInConfig {
    static let githubClientID = "Iv23li3chUIOeoWqDV2u"
    static let githubAppSlug = "omasiv"
    static let gitlabClientID = "8bc919c527ab53b2ddae8000c169e5677d687d13c38ee984e5f3cc9d61a454b2"
}
