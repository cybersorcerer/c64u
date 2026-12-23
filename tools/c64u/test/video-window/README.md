# Video window test

Opens the video window (`c64u streams listen video`) on a real Windows or Linux desktop, types,
clicks and moves in it like a user would, and reads from the C64's memory what arrived. Run it
before a release that touches the window, its input or Ebitengine.

```sh
./run.sh windows user@windows-vm c64u.example.org              # everything
./run.sh linux user@linux-vm c64u.example.org rate keys        # some of it
```

The first argument after the system is the machine with the desktop, reached over ssh with a key.
The second is the C64 Ultimate as that machine sees it. The programs are built with make and copied
over; an installed `c64u` stays as it is. The exit code is 0 when every check passed.

| Test    | Checks                                                                          |
| ------- | ------------------------------------------------------------------------------- |
| `rate`  | `"` typed 30 times each with a German, US and French layout, none without Shift |
| `keys`  | characters, cursor, Home, Return, Backspace, F1-F8, C=, CTRL, RUN/STOP, RESTORE |
| `modes` | position mode (Mod+K), keyboard joystick (Mod+J) and swapped ports (Mod+P)      |
| `pad`   | a simulated Xbox 360 pad, Linux only                                            |
| `menu`  | Ultimate menu (Mod+U) and reset (Mod+R twice)                                   |
| `mouse` | capture (Mod+L), motion and buttons                                             |

## What it needs

- **The C64** switched on, at the BASIC prompt, in uppercase mode. It gets reset, and whatever runs
  on it is gone. One test at a time: two of them type into the same C64.
- **Hands off** the desktop while it runs. The test stops when another window takes the focus.
- **Windows**: the user logged in with the desktop open, over RDP for example, and the RDP window not
  minimized. On the first run the firewall asks about `c64u-video.exe`: allow it and start again.
- **Linux**: GNOME on Wayland, the desktop unlocked, Python 3 and `xprop`, and access to
  `/dev/uinput` until the next reboot:

  ```sh
  sudo setfacl -m u:$USER:rw /dev/uinput     # take it back with: sudo setfacl -b /dev/uinput
  ```

The layouts it switches to are put back at the end.

Real gamepads, the mouse in GEOS and sessions on X11 are not covered.
