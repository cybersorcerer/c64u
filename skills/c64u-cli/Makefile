# Verify the reference against the CLI it documents.
#
#   make check   references/commands.md and the CLI have the same commands and
#                flags, and SKILL.md names the release this tree builds
#
# There is nothing to build here; the skill is documentation. What can rot is
# the command list, so that is what gets checked.

.PHONY: check clean

check:
	@sh check.sh

# Nothing is built here; the clean of ../Makefile calls every skill.
clean:
	@:
