# Identity

Identity loads a ziti identity's keys, certificates and CAs into TLS credentials, for Phantom's Go components (controller, router, SDK, tunnelers) through `transport`. The simple path must be the obvious one.

## How work moves

- An issue says what must be true for the user. How to get there is yours to decide.
- What the work stands on comes first: an approved design and the components it needs. If one is missing, make that before the feature.
- Take related issues together and finish them one after another in the same checkout.
- Hand in small. Name the pieces of a larger piece of work before you start, build and land the first, and open an issue for each of the others that somebody else can do beside you.
- Commit each piece that works by itself, and land it on `dev`. `main` is what is released, and moves only by a deliberate release of a version that was tried as built.
- A change is finished when you have used it in the running app as that user would, including what must be refused, and it is on `dev`.
- Most changes land without a review and are improved from there. Before landing, one fresh agent reviews a change only if it can let the wrong person in, lose or change saved work, send or show a customer something wrong, or change how releases are made. It gets those risks, not your opinion, and answers with what must be fixed. Fix that and land, without a second round. In doubt, land it.
- Fix forward. If `dev` is broken, fixing it comes first, whoever broke it.
- If the issue leaves something open, choose what fits its intent best, say so on the issue and keep going. Ask only when you lack access.
- Before a release, one agent tries to break in.

## Signals, not limits

- A number never stops, refuses or gives up work. No maximum of minutes, sizes, tries or lines that ends something. It may only say: look here.
- Before you write one, ask what it protects, what could be measured instead, and who looks when the signal comes. Build that.
- Fixed may stay: security and access, a promise to a customer, and how long a call over the network waits before it tries again.

## The check

- It runs the steps in `tools/steps.ts` that look at the files you changed. `covers` says which files a step looks at. A new step gets a `covers`, unless it must see every change.
- `all` runs everything. That happens right after landing and before a release. You don't need it for your own change.
- When it takes longer than your work did, that is worth an issue of its own: name the step and its seconds.
- Workflows on GitHub start only by hand. The check is what decides.

## Tests

- Don't add any. Build it, use it, land it. A missing test is never a finding.
- The only exceptions are mistakes that would let the wrong person in, break encryption or keys, lose or change saved data, break an upgrade, or send a customer something wrong. One strong test per subject is enough. It has to be worth carrying forever.
- `testLimit` in `.factory.json` is how much test code this repository may hold. It starts at zero. Going over it never blocks a change: it lands with a warning, and a reviewer decides, not the builder.
  - A test that isn't worth it comes out.
  - For one that is, a stale or repeated test makes room first.
  - Only when nothing can go does the reviewer raise the limit, with one line on why.
- In a review, sound code gets MERGE, whatever tests it brings. The reviewer names the tests that should go. BLOCK is only for wrong code. Nothing about tests refuses or delays a change: a reviewer only warns. The one exception: a change that deletes the last guard on one of the cases above gets BLOCK, with the smallest way to bring that guard back.
- A test that fails at random is deleted. Nobody tunes tests while features wait.
- Trying something in a throwaway test is fine if you really need it. Never commit it.

## Layout

A Go library (module `github.com/openziti/identity`), a fork of OpenZiti's that `main` keeps.

- `*.go` at the root: package `identity`. `config.go` reads an identity's configuration (key, cert, server cert, CA as `file://`, `pem:` or `engine:`), `identity.go` turns it into TLS credentials, `ca_pool.go` and `chains.go` build CA pools and certificate chains, `identity_watcher.go` reloads them when the files change, `token.go` holds a loaded identity (`TokenId`) and its TLS configs.
- `certtools/`: loading keys and certificates, including keys behind an engine.
- `engines/`: hardware keys, `pkcs11/` and `parsec/`.
- `dotziti/`: identities named in `~/.ziti/identities.yml`.
- `testdata/`: certificates and keys the tests read.

## How we write code

- Names, types and file paths explain the code. Read the nearest existing example and match it.
- Parts depend on each other in one direction only. What two of them need moves below both; it never makes them depend on each other.
- Fix the cause, however large the change. If that truly can't happen now, open an issue and mark the spot `WORKAROUND(#issue): reason`.
- Screenshots, mockups, logs and notes go on the issue, not into the repository.

When something works but is not yet good to look at or to use, use the `polish` skill. If the same kind of mistake happens twice, use the `correct-pattern` skill. Do not load general planning, building or review skills for this project.
