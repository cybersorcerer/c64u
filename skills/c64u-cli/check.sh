#!/bin/sh
# Checks the command reference against the CLI, in both directions.
#
# A reference listing a removed or renamed command or flag is worse than no
# reference: an agent follows it, the call fails, and the failure looks like a
# device problem. One the reference leaves out is never used. The version named
# in SKILL.md has to match the release this tree builds.
#
# The check walks the CLI's own command tree and compares sets. Asking
# "<command> --help" is not usable as a probe: cobra answers successfully for an
# unknown subcommand by printing the parent's help, so a made-up command would
# pass. Nothing is executed here, only help output is parsed.

set -eu

C64U=${C64U:-../../tools/c64u/build/c64u}
DOC=references/commands.md
RELEASE=$(sed -n 's/^RELEASE := //p' ../../tools/c64u/Makefile)

if [ ! -x "$C64U" ]; then
    echo "SKIP: $C64U not built - run 'make -C tools/c64u build'"
    exit 0
fi

subcommands() {
    $C64U "$@" --help 2>/dev/null |
        sed -n '/^Available Commands:/,/^$/p' |
        sed -n 's/^  \([a-z][a-z0-9-]*\) .*/\1/p'
}

# The tree is at most three levels deep (c64u streams listen video).
actual=$(
    for a in $(subcommands); do
        echo "$a"
        for b in $(subcommands "$a"); do
            echo "$a $b"
            for c in $(subcommands "$a" "$b"); do
                echo "$a $b $c"
            done
        done
    done | sort -u
)

# Command lines in the doc start with "c64u "; keep the leading lowercase words,
# which form the command path, and drop arguments and flags. "machine pause |
# resume" stands for two commands: each word after a bar replaces the last word
# of the first path. Bars inside [] separate flags, not commands.
documented=$(
    sed -n 's/^c64u //p' "$DOC" | sed 's/ *#.*//; s/\[[^]]*\]//g' |
    awk '
        function path(s) {
            return match(s, /^[a-z][a-z0-9-]*( [a-z][a-z0-9-]*)*/) ? substr(s, 1, RLENGTH) : ""
        }
        {
            n = split($0, alt, / *\| */)
            first = path(alt[1])
            if (first == "") next
            print first
            group = first
            sub(/ ?[^ ]*$/, "", group)
            sub(/ *$/, "", alt[1])
            if (alt[1] != first) next    # has arguments: a shell pipe
            for (i = 2; i <= n; i++) {
                split(alt[i], word, " ")
                print (group == "" ? "" : group " ") word[1]
            }
        }' | sort -u
)

has_children() {
    echo "$actual" | grep -q "^$1 "
}

# Walk the words of a documented line. A word is part of the command path while
# it names a real subcommand. The first word that does not is either an argument
# - fine, if the path so far is a leaf command - or a command that no longer
# exists, which is the whole point of this check.
fail=0
count=0
for entry in $(echo "$documented" | tr ' ' '\037'); do
    line=$(echo "$entry" | tr '\037' ' ')
    count=$((count + 1))
    path=""
    for word in $line; do
        candidate=${path:+$path }$word
        if echo "$actual" | grep -qx "$candidate"; then
            path=$candidate
            continue
        fi
        if [ -z "$path" ] || has_children "$path"; then
            printf '  FAIL  documented but not in the CLI: c64u %s\n' "$candidate"
            fail=$((fail + 1))
        fi
        break                           # the rest of the line is arguments
    done
done

# The other direction: every command without subcommands is documented. cobra
# adds "completion" itself; its shells are arguments as far as the doc goes.
undocumented() {
    echo "$actual" | grep -v '^completion' | while read -r path; do
        has_children "$path" && continue
        echo "$documented" | grep -qE "^$path( |\$)" || echo "$path"
    done
}
for entry in $(undocumented | tr ' ' '\037'); do
    printf '  FAIL  in the CLI but not documented: c64u %s\n' "$(echo "$entry" | tr '\037' ' ')"
    fail=$((fail + 1))
done

# Flags are compared as one set over all commands, by their long name.
long_flags() {
    sed -n '/^Flags:/,/^$/p' | sed -n 's/^ *\(-[a-zA-Z], \)\{0,1\}--\([a-z][a-z0-9-]*\).*/\2/p'
}
cli_flags=$(
    {
        $C64U --help | long_flags
        echo "$actual" | grep -v '^completion' | while read -r path; do
            # shellcheck disable=SC2086  # the path is meant to split into words
            $C64U $path --help | long_flags
        done
    } | grep -vx help | sort -u
)
doc_flags=$(
    grep -oE '(^|[^a-z0-9-])--[a-z][a-z0-9-]*' "$DOC" | sed 's/.*--/--/; s/^--//' | sort -u
)
for flag in $cli_flags; do
    if ! echo "$doc_flags" | grep -qx -- "$flag"; then
        printf '  FAIL  in the CLI but not documented: --%s\n' "$flag"
        fail=$((fail + 1))
    fi
done
for flag in $doc_flags; do
    if ! echo "$cli_flags" | grep -qx -- "$flag"; then
        printf '  FAIL  documented but not in the CLI: --%s\n' "$flag"
        fail=$((fail + 1))
    fi
done

if ! grep -qF "Written for c64u $RELEASE." SKILL.md; then
    printf '  FAIL  SKILL.md does not say "Written for c64u %s."\n' "$RELEASE"
    fail=$((fail + 1))
fi

printf '%d documented commands and %d flags checked, %d problems\n' \
    "$count" "$(echo "$cli_flags" | wc -l)" "$fail"
[ "$fail" -eq 0 ]
