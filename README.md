# srev-cli

A small Go utility that reverses the order of runes or words in a string. The
default unit is the rune; `--mode words` reverses whitespace-delimited words
while leaving the gaps between them untouched.

```
git clone https://github.com/ripatte/srev-cli
go run . "alpha-beta" --mode words
printf 'alpha beta\n' | go run . --mode words
```

Tests run with `go test ./...`. Invalid UTF-8 input decodes to U+FFFD, the same
result as a plain `[]rune` conversion.
