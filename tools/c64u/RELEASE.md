# Releasing c64u

The steps are in the [README](../../README.md#releasing). Before tagging:

- [ ] `RELEASE` in `Makefile` and the version in `../../skills/c64u-cli/SKILL.md` are bumped
- [ ] "What's New" in the README covers every commit since the last tag
- [ ] README and skills describe every changed command, flag and config key
- [ ] `make build test lint` and `make -C ../../skills check` pass
- [ ] `main` is pushed and CI is green

After the Release workflow has created the release:

- [ ] `make release-assets` attached the skill archives and `wedge.crt`
- [ ] A downloaded binary reports the right version with `c64u version`
