# Hardware Tests

How to write a test script that runs against a real C64 Ultimate, back to back with other tests,
without flakes and without false passes. Everything here was measured on a C64 Ultimate with
firmware 1.2.1.

## What a call costs

| Call | Time |
|---|---|
| `machine read-mem ADDR --length 1` | about 0.06 s |
| `machine read-mem 2000 --length 8000` | about 0.08 s |
| `machine input tap:x` | the key is down about 0.1 s |

A read costs the same whatever its length, so read one block and pick bytes out of it rather
than reading byte by byte. A polling loop spins at roughly 16 reads a second: give it a deadline
in seconds, not a count of reads.

## Wait for state, never for time

Every step the test takes must leave something in memory the test can wait for: a length that
grew, a counter that moved, a flag the program sets when it is ready. Poll that, with a
deadline:

```sh
# wait_byte ADDR HEX SECONDS - until the byte reads HEX, or give up
wait_byte() {
        _deadline=$(( $(date +%s) + $3 ))
        while [ "$(c64u machine read-mem "$1" --length 1 --raw | od -An -tx1 | tr -d ' \n')" != "$2" ]; do
                [ "$(date +%s)" -lt "$_deadline" ] || return 1
        done
}
```

A `sleep` long enough for the slowest run is wasted on every other run, and still fails the day
the machine is slower. Keep `sleep` for what is itself a duration - holding a key for a second.

When you own the program, give it the byte to wait for: a "ready" flag set once the main loop
runs, cleared at start-up. One byte at a fixed address is enough.

## RAM survives a reset

`machine reset`, `machine reboot` and `runners run-crt` do not clear memory. A "ready" flag, a
counter or a buffer can still hold what the previous run left there, and the test passes before
the program has done anything. Either:

- **Poison first.** Before starting the program, write values it would never produce into what
  the test reads (`write-mem c0ff 00`, a buffer full of `ee`). Only the program can turn them
  into the expected result.
- **Watch the value leave and come back.** When the program sets the flag itself during start-up
  and poisoning would be undone, wait for it to change away from "done" first, then for "done".
  A helper that does both must be called once per start, not once per check.

## Typing with `machine input`

`machine input` drives the key matrix, so it reaches programs that scan the keyboard themselves.
Each character needs one or more calls:

| Character | Events |
|---|---|
| `a`-`z`, `0`-`9` | `tap:a` |
| space | `tap:space` - a literal `" "` is not an event name |
| capital, shifted symbol | three separate calls: `press:left_shift`, `tap:b`, `release:left_shift` |

**Shift needs its own calls.** One call is one batch, applied atomically, so
`machine input press:left_shift tap:b release:left_shift` lets go of shift with the key: it typed
`b`, never `B`, in 38 of 38 tries in BASIC and in a program with its own scan. `tap:left_shift+b`
worked for the KERNAL scan (16 of 16) but only 7 of 22 times in a program that decodes the key
on its own - whether it works depends on the program. Three calls worked 38 of 38.

**Spell out the capitals in a shell `case`.** In a UTF-8 locale `[A-Z]` collates as `aAbB...`
and matches `b` to `z` as well, so every letter but `a` gets shifted. Use
`[ABCDEFGHIJKLMNOPQRSTUVWXYZ]`, or run the script under `LC_ALL=C`.

```sh
type_text() {
        printf '%s\n' "$1" | fold -w1 | while IFS= read -r c; do   # \n: fold's last line needs one
                case "$c" in
                " ") c64u machine input tap:space ;;
                [ABCDEFGHIJKLMNOPQRSTUVWXYZ])
                        c64u machine input press:left_shift
                        c64u machine input "tap:$(printf %s "$c" | tr A-Z a-z)"
                        c64u machine input release:left_shift ;;
                *) c64u machine input "tap:$c" ;;
                esac >/dev/null
        done
}
```

Check the result by reading the buffer back, not by trusting the calls: they all succeed whether
or not the program saw a shift.

## Key repeat

A tap holds the key about 0.1 s. A program whose repeat delay is counted in passes through its
main loop, not in frames, repeats a tapped key: one tap gave three characters, one second held
gave eighty. A test that holds a key for a known time catches that:

```sh
c64u machine input press:m; sleep 1; c64u machine input release:m
```

With a half-second delay and a repeat every three frames that gives about ten characters; the
two calls add about a tenth of a second, so allow a range (9 to 15) rather than an exact count,
and require at least one so a key that never arrived cannot pass.

## A clean machine

| Command | Leaves |
|---|---|
| `machine reset` | the start-up of whatever is plugged in - a cartridge started with `run-crt` starts again |
| `machine reboot` | BASIC, with the temporary cartridge gone |
| `machine input release-all` | no injected key or joystick held |

End every test with `release-all`, even on failure (`trap ... EXIT`): a key left held by a
failed run breaks the next test in ways that look like its own bug.

## Before blaming the device

When a check fails intermittently, first make sure it read the right run's result: print the
value it waited for and the time it waited. Most "the device lags" turned out to be a wait that
returned at once on a value the previous run had left.
