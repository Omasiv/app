import Foundation
import OmasivKit
import OmasivSync
import Testing

@testable import OmasivUI

private func token(_ label: String, host: String = "netlify", accounts: [String] = []) -> SyncedDeployToken {
    SyncedDeployToken(
        host: host, label: label, accounts: accounts.map { DeployAccountRef(id: $0, name: $0) },
        updatedAt: Date(timeIntervalSince1970: 0))
}

private func site(_ name: String, _ token: SyncedDeployToken?) -> Site {
    Site(
        name: name, url: "https://github.com/a/\(name).git", deployHost: token?.host, deployProject: "p",
        deployTokenID: token?.id)
}

@Suite("What the deploy hosts page says")
struct DeployTokensTests {
    private let work = token("Work", accounts: ["Acme", "Home"])

    private func row(_ names: [String], present: Bool = true, shared: Bool = false) -> DeployTokens.Row {
        DeployTokens(
            tokens: [work], sites: names.map { site($0, work) } + [site("Other", nil)],
            present: present ? [work.id] : [], shared: shared ? [work.id] : []
        ).sections[0].rows[0]
    }

    @Test func eachHostHasASectionInOrder() {
        let tokens = DeployTokens(
            tokens: [token("V", host: "vercel"), work, token("X", host: "unknown")], sites: [], present: [], shared: [])
        #expect(tokens.sections.map(\.host) == [.netlify, .vercel, .cloudflarePages])
        #expect(tokens.sections.map { $0.rows.map(\.token.label) } == [["Work"], ["V"], []])
    }

    @Test func aRowNamesTheSitesThatUseIt() {
        #expect(row(["Field Notes", "Darkroom"]).uses == "Used by Field Notes, Darkroom")
        #expect(row([]).uses == "Not used by any site yet")
        #expect(row([]).accounts == "Acme, Home")
    }

    @Test func aTokenThatIsNotOnThisDeviceSaysSo() {
        #expect(row([], present: false).needsToken)
        #expect(!row([]).needsToken)
    }

    @Test func removingSaysWhatHappensToTheSites() {
        #expect(
            row(["Field Notes"]).removeMessage
                == "Field Notes uses this token. It stops showing its deploy status until you choose another.")
        #expect(
            row(["Field Notes", "Darkroom"], shared: true).removeMessage
                == "Field Notes and Darkroom use this token. They stop showing their deploy status until you choose another. Your other devices lose it too."
        )
        #expect(row(["A", "B", "C", "D"]).removeMessage.hasPrefix("A, B and 2 more use this token."))
        #expect(row([]).removeMessage == "No site uses this token.")
        #expect(row([], shared: true).removeMessage == "No site uses this token. Your other devices lose it too.")
    }
}

@Suite("Choosing a site's project")
struct DeployProjectChoiceTests {
    private func project(_ id: String, _ name: String, account: String = "", kind: String = "") -> DeployProject {
        DeployProject(id: id, name: name, account: account, kind: kind)
    }

    private func choice(_ saved: String, _ name: String = "", _ projects: [DeployProject]?) -> DeployProjectChoice {
        DeployProjectChoice(host: .cloudflarePages, saved: saved, savedName: name, projects: projects)
    }

    @Test func optionsNameTheAccountOnlyWhenThereAreSeveral() {
        let one = [project("1", "blog", account: "Acme"), project("2", "api", account: "Acme", kind: "worker")]
        #expect(choice("", "", one).options.map(\.title) == ["blog", "api (Worker)"])
        let two = one + [project("3", "blog", account: "Home")]
        #expect(
            choice("", "", two).options.map(\.title) == ["Acme / blog", "Acme / api (Worker)", "Home / blog"])
        #expect(choice("", "", two).selected == nil)
    }

    @Test func theSavedProjectShowsBeforeTheListAndWhenItIsNotInIt() {
        for projects in [nil, [], [project("pages/a/other", "other")]] as [[DeployProject]?] {
            let choice = choice("pages/a/blog", "Blog", projects)
            #expect(choice.selected == "pages/a/blog")
            #expect(choice.options.first == .init(id: "pages/a/blog", title: "Blog"))
        }
        // Without a name the id is all there is to show.
        #expect(choice("pages/a/blog", "", nil).options == [.init(id: "pages/a/blog", title: "pages/a/blog")])
    }

    @Test func anotherTokenKeepsTheProjectOnlyWhenItReadsIt() {
        func selected(_ projects: [DeployProject]?) -> DeployProjectChoice {
            DeployProjectChoice(
                host: .netlify, saved: "s1", savedName: "Blog", projects: projects, isSavedToken: false)
        }
        #expect(selected([project("s1", "blog")]).selected == "s1")
        #expect(selected([project("s2", "other")]).selected == nil)
        #expect(selected([project("s2", "other")]).options.map(\.id) == ["s2"])
        #expect(selected(nil).options.isEmpty)
    }

    @Test func aSavedProjectInTheListIsShownOnce() {
        let choice = choice("pages/a/blog", "Old name", [project("pages/a/blog", "blog")])
        #expect(choice.options == [.init(id: "pages/a/blog", title: "blog")])
        #expect(choice.selected == "pages/a/blog")
    }

    @Test func aPlainCloudflareNameIsMatchedToTheOnlyProjectWithThatName() {
        #expect(choice("blog", "", [project("pages/a/blog", "blog")]).selected == "pages/a/blog")
        let two = [project("pages/a/blog", "blog"), project("pages/b/blog", "blog")]
        #expect(choice("blog", "", two).selected == nil)
        #expect(choice("blog", "", two).options.map(\.id) == ["pages/a/blog", "pages/b/blog"])
        #expect(choice("blog", "", nil).selected == nil)
        #expect(choice("blog", "", nil).options.isEmpty)
    }

    @Test func anUntouchedDeployIsNotSavedAgain() {
        let token = token("Work", host: "cloudflare-pages")
        func unchanged(_ saved: String, host: DeployHost = .cloudflarePages, picked: String? = nil) -> Bool {
            var blog = site("blog", token)
            blog.deployProject = saved
            return choice(saved, "", [project("pages/a/x", "x")])
                .isSaved(on: blog, host: host, token: token.id, picked: picked)
        }
        // An old plain name that matches nothing needs a choice, but not before another setting can be saved.
        #expect(unchanged("blog"))
        #expect(unchanged("pages/a/x") == false, "the name is new")
        #expect(!unchanged("blog", picked: "pages/a/x"))
        #expect(!unchanged("blog", host: .netlify))
    }

    @Test func theNameToSaveIsTheProjectsOwn() {
        let projects = [project("w", "api", account: "Acme", kind: "worker"), project("p", "x", account: "Home")]
        #expect(choice("", "", projects).name(of: "w") == "api")
        #expect(choice("pages/a/old", "Old", projects).name(of: "pages/a/old") == "Old")
    }
}
