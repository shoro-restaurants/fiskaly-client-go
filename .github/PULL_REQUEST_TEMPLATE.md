## What & why

<!-- What does this change do, and why? Link any related issue. -->

## Checklist

- [ ] PR title is a [conventional commit](https://www.conventionalcommits.org/) (`feat:`, `fix:`, `docs:`, `ci:`, `chore:` …) — it becomes the squash-merge subject
- [ ] `make check` passes locally (build + vet + race tests)
- [ ] New behavior is covered by tests (changed packages stay ≥80%)
- [ ] I did **not** hand-edit `signit/genapi/genapi.gen.go` (changes go through the spec + `make gen`)
- [ ] Docs/CHANGELOG updated if behavior changed
