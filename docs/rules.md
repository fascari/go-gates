# Style rules

The style check reads the changed Go files with analyzers. A `HARD` finding fails the run and a `WARN` finding does not. Without `--all`, a `HARD` finding that was there before the change only warns (see [old code](https://github.com/fascari/go-gates/blob/main/docs/check.md#old-code)). A rule your project does not follow can be waived with `--waive`, which turns its `HARD` findings into warnings.

| Code | Level | What it reports |
|---|---|---|
| S1 | HARD | a file name with an underscore, other than `_test.go` and platform suffixes such as `_linux` |
| S2 | HARD | a test file named `export_test.go` or `*_internal_test.go` |
| S3 | HARD | a test that uses testify `assert` instead of `require` |
| S5 | WARN | `time.Now` in a test |
| S6 | HARD | a table test row written on one line |
| S7 | WARN, HARD when the project generates mocks | a hand-written fake, stub or mock struct in a test |
| S8 | HARD | `os.Exit` or `log.Fatal` outside package `main` |
| S9 | WARN | a ticket id in a test or subtest name |
| S10 | WARN | an `ID` field set to an integer literal in a test |
| S11 | WARN | a package doc comment that starts with `Package` |
| S13 | HARD | a function or closure body collapsed onto the signature line |
| S15 | HARD | a nested `append` when the Go version of the file has `slices.Concat` |
| S17 | HARD | a struct literal with several named fields on one line |
| S18 | WARN | a goroutine that does not recover from a panic |
| S19 | HARD | a function with more than 3 parameters, not counting `context.Context`. A method an imported interface requires is accepted |
| S20 | HARD | a domain package that imports another domain. See [domains](https://github.com/fascari/go-gates/blob/main/docs/check.md#domains) |
| S21 | HARD | an `else` branch |
| S22 | HARD | a function or method with a `Get` or `Set` prefix. A method an imported interface requires is accepted |
| S23 | HARD | an error logged and then returned by the same block, wrapped or not. Returning another error is accepted |
| S24 | HARD | a matched error, as in `errors.Is(err, sql.ErrNoRows)`, answered with an empty struct or a nil pointer and no error. A local variable that was never filled counts as empty |
| S25 | HARD | a file named for a bucket, such as `types.go`, `utils.go` or `helpers.go`. `usecase/<operation>/types.go` is accepted |
| S26 | HARD | a test file with no test |
| S27 | HARD | a test file that matches no source file of its directory. A file with a build constraint, `example_test.go` and a package of tests only are accepted |
| S28 | HARD | a test with no build constraint that opens a database or calls a remote address. A local `httptest` server is accepted |
| S29 | WARN | a constructor or method in another file than its type, once per type and file. A file for one platform or with a build constraint is accepted |
| S30 | HARD | an unexported function with one caller that only passes its parameters to another function. One that adds an argument, such as a query, and a file for one platform or with a build constraint are accepted |
| S31 | HARD | an exported function of a domain that takes a context and returns a sentinel error unwrapped. See [domains](https://github.com/fascari/go-gates/blob/main/docs/check.md#domains) |
| S32 | HARD | a test that reduces a list of structs to some of their fields and compares only those |
| S33 | HARD | a warning or error log inside `err != nil` when nothing in that branch reads the error. Calls to the `log` package are not covered |
| S34 | WARN | a test or a test file the change removes, or a `t.Skip` it adds, compared with `HEAD` or with the merge base of `--base` |
| S35 | WARN | an HTTP handler that rejects a request it cannot decode, when nothing in that branch reads the error |
| S36 | HARD | a function named like a query, such as `NextNumber`, that writes through SQL text or gorm. A write made by a function it calls is not seen |
| S37 | WARN | a test that expects an untyped or basic constant of the package it tests. A constant of a named type is accepted |
| S38 | WARN | a test that checks the length of a list of structs and then a field of one element |
| S39 | WARN | an exported struct that embeds a type |
| S40 | WARN | a numeric enum whose first member is zero and is not named for unknown, none or similar |
| S41 | WARN | an entity of the same module loaded and discarded, as in `_, err := findLoan(id)` |
| S42 | HARD | a `//line` directive in a file that is not generated, because it hides the file from every check |
| S43 | WARN | two or more identical bare `""`, `0`, `nil`, `true` or `false` side by side in one call, as in `find(id, "", "")`. Tests, `time.Date`, the `flag` package, builtins and variadic arguments are accepted |
| S44 | WARN | a default written as `if x == "" { x = fallback }`, or replaced as in `if given != "" { x = given }`, also for `0` and `nil`, when the Go version of the file has `cmp.Or`. A fallback that calls a function, indexes, follows a pointer or builds a value is accepted, because `cmp.Or` always evaluates it. So are functions, slices and maps, which `cmp.Or` does not take, and a variable of type `error` |
| S45 | HARD | a comment that gives no reason: it has none of the words `because`, `so`, `otherwise`, `unless` and `until`. A project whose linter demands doc comments can [accept them](https://github.com/fascari/go-gates/blob/main/docs/check.md#doc-comments) |
| S46 | HARD | a comment longer than two lines, counting the lines of a comment block without its directives |
| S47 | HARD | any comment in a `_test.go` file |

S45, S46 and S47 also read a comment at the end of a code line, and never report the same comment twice: S47 wins, then S46. They accept directives such as `//go:embed` and `//nolint`, build constraints, cgo preambles, generated files, the `// Output:` of an example and a comment on a blank import. A comment that starts with `TODO` or `FIXME` only has to respect S46. The package doc comment of a source file belongs to S11.

S45 and S46 also accept a license header and tool annotations. A license header is the first comment of the file, above the package clause with an empty line between them, and contains `Copyright` or `SPDX-License-Identifier`. A build constraint may come before it. An annotation is a line that starts with `// @`, as swaggo uses. In a comment that mixes prose and annotations, only the prose is judged. S47 accepts neither.

S34 compares the test files the change touches, so it needs git history. A test that moved to another file or was renamed is not reported. A new test that skips inside an `if`, for example when a tool is missing, is not reported either. A test merged into a table, or removed together with the code it tested, is reported, which is why it only warns.

S4, S14 and S16 are not part of go-gates. They live in the rules of the golangci config.

Each finding prints the code, the file and the line. The fix is printed the first time a message appears, for example:

```text
HARD  S8   lib.go:10  exit outside package main skips deferred cleanup
```
