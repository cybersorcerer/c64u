#!/usr/bin/env python3
"""Types into the video window with virtual kernel input devices and reads the
result from the C64's memory.

    linux.py DEVICE TEST...

Started by run.sh over ssh; c64u and c64u-video lie beside this file. Needs a
GNOME session of the same user, unlocked, and write access to /dev/uinput.
"""
import collections, fcntl, glob, http.client, os, re, struct, subprocess, sys, time

HERE = os.path.dirname(os.path.abspath(__file__))
DEVICE, TESTS = sys.argv[1], sys.argv[2:]
fails = 0


class Stop(Exception):
    pass


def check(name, got, want):
    global fails
    if got == want:
        print(f'PASS {name}: {got}')
    else:
        fails += 1
        print(f'FAIL {name}: {got} (want {want})')


# --- the C64 ---

c64 = http.client.HTTPConnection(DEVICE, timeout=5)


def request(method, path):
    c64.request(method, path)
    return c64.getresponse().read()


def read(addr, n):
    return request('GET', f'/v1/machine:readmem?address={addr:04X}&length={n}')


def peek(addr):
    return read(addr, 1)[0]


def poke(addr, value):
    request('PUT', f'/v1/machine:writemem?address={addr:04X}&data={value:02X}')


def steady(addr):
    """The KERNAL's keyboard scan clears $CB and $DC00 for a moment: the value seen most."""
    return f'{collections.Counter(peek(addr) for _ in range(7)).most_common(1)[0][0]:02X}'


def text(addr, n):
    codes = (b & 0x7F for b in read(addr, n))
    return ''.join('@' if c == 0 else chr(64 + c) if c < 27 else chr(c) if c < 64 else '~' for c in codes)


def pos():
    return f'{peek(0xD6)},{peek(0xD3)}'


# --- input devices, see linux/uinput.h ---

EV_KEY, EV_REL, EV_ABS = 1, 2, 3
UI_SET_EVBIT, UI_SET_KEYBIT, UI_SET_RELBIT, UI_SET_ABSBIT = 0x40045564, 0x40045565, 0x40045566, 0x40045567
UI_DEV_SETUP, UI_ABS_SETUP, UI_DEV_CREATE, UI_DEV_DESTROY = 0x405C5503, 0x401C5504, 0x5501, 0x5502


class Input:
    def __init__(self, name, keys=(), rels=(), axes=(), ids=(3, 0x1234, 0x5678, 1)):
        self.f = os.open('/dev/uinput', os.O_WRONLY | os.O_NONBLOCK)
        for kind, used in ((EV_KEY, keys), (EV_REL, rels), (EV_ABS, axes)):
            if used:
                fcntl.ioctl(self.f, UI_SET_EVBIT, kind)
        for k in keys:
            fcntl.ioctl(self.f, UI_SET_KEYBIT, k)
        for r in rels:
            fcntl.ioctl(self.f, UI_SET_RELBIT, r)
        fcntl.ioctl(self.f, UI_DEV_SETUP, struct.pack('<4H80sI', *ids, name.encode(), 0))
        for axis, lo, hi in axes:
            fcntl.ioctl(self.f, UI_SET_ABSBIT, axis)
            fcntl.ioctl(self.f, UI_ABS_SETUP, struct.pack('<HH6i', axis, 0, 0, lo, hi, 0, 0, 0))
        fcntl.ioctl(self.f, UI_DEV_CREATE)

    def send(self, kind, code, value):
        for event in ((kind, code, value), (0, 0, 0)):
            os.write(self.f, struct.pack('<qqHHi', 0, 0, *event))

    def close(self):
        fcntl.ioctl(self.f, UI_DEV_DESTROY)
        os.close(self.f)


# Key codes, named after the German labels.
KEY = dict(Esc=1, Sz=12, BS=14, Plus=27, Enter=28, LCtrl=29, OUml=39, Quote=40, LShift=42, Dot=52, LAlt=56,
           RAlt=100, Home=102, Up=103, PgUp=104, Left=105, Right=106, Down=108)
for row, first in (('1234567890', 2), ('QWERTZUIOP', 16), ('ASDFGHJKL', 30), ('YXCVBNM', 44)):
    KEY.update({label: first + i for i, label in enumerate(row)})
KEY.update({f'F{i}': 58 + i for i in range(1, 9)})


# --- the window ---

def output(*cmd):
    return subprocess.run(cmd, capture_output=True, text=True).stdout


def title():
    active = re.search(r'0x[0-9a-f]+', output('xprop', '-root', '_NET_ACTIVE_WINDOW'))
    name = active and re.search(r'= "(.*)"', output('xprop', '-id', active.group(), '_NET_WM_NAME'))
    return name.group(1) if name else ''


def guard():
    if not title().startswith('C64 Ultimate'):
        raise Stop('the video window lost the focus')


def press(*names):
    guard()
    for n in names:
        keyboard.send(EV_KEY, KEY[n], 1)
        time.sleep(.025)


def release(*names):
    for n in reversed(names):
        keyboard.send(EV_KEY, KEY[n], 0)
        time.sleep(.015)


def tap(*names):
    press(*names)
    time.sleep(.06)
    release(*names)
    time.sleep(.09)


def type_(s):
    for ch in s:
        tap(ch)


def hold(names, *addrs):
    press(*names)
    time.sleep(.2)
    v = ' '.join(steady(a) for a in addrs)
    release(*names)
    time.sleep(.15)
    return v


def mod(name):
    tap('LCtrl', 'LShift', name)
    time.sleep(.25)


def clear():
    # Quote mode would type the clear key instead of obeying it.
    poke(0xD4, 0)
    poke(0xD8, 0)
    tap('LShift', 'Home')
    time.sleep(.2)


SOURCES = ('org.gnome.desktop.input-sources', 'sources')


def layout(name):
    subprocess.run(['gsettings', 'set', *SOURCES, f"[('xkb', '{name}')]"], check=True)
    time.sleep(1)


# --- the tests ---

LINES = (('Up', 1), ('Down', 2), ('Left', 4), ('Right', 8), ('LCtrl', 16))


def rate():
    for name, label, names in (('de', 'German Shift+2', ('LShift', '2')), ('us', 'US Shift+quote', ('LShift', 'Quote')),
                               ('fr', 'French 3', ('3',))):
        layout(name)
        clear()
        for _ in range(30):
            tap(*names)
            time.sleep(.05)
        time.sleep(.3)
        check(f'{label}, 30 times', text(0x400, 30), '"' * 30)
    layout('de')


def keys():
    type_('AB')
    for names in (('LShift', '2'), ('RAlt', 'Q'), ('LShift', 'Dot'), ('LShift', 'Plus')):
        tap(*names)
    type_('YZ')
    time.sleep(.3)
    check('typed ab"@:*yz', text(0x400, 9), 'AB"@:*YZ ')
    clear()
    check('Shift+Home clears', pos(), '0,0')
    for names, label, want in ((('Down', 'Down', 'Right', 'Right', 'Right'), 'cursor down, right', '2,3'),
                               (('Up', 'Left'), 'cursor up, left', '1,2'), (('Home',), 'Home', '0,0')):
        for n in names:
            tap(n)
        time.sleep(.2)
        check(label, pos(), want)
    clear()
    for n in ('A', 'B', 'BS', 'OUml', 'C'):
        tap(n)
    time.sleep(.2)
    check('Backspace, umlaut ignored', text(0x400, 5), 'AC   ')
    clear()
    tap('LShift', 'Sz')
    for n in ('1', 'Plus', '2', 'Enter'):
        tap(n)
    time.sleep(.4)
    check('Return: ?1+2', text(0x428, 3), ' 3 ')
    # A running program keeps the function keys from doing anything at the prompt.
    clear()
    for line in ('10GOTO10', 'RUN'):
        type_(line)
        tap('Enter')
        time.sleep(.4)
    for i, want in enumerate(('04 00', '04 01', '05 00', '05 01', '06 00', '06 01', '03 00', '03 01'), 1):
        check(f'F{i} (matrix, shift)', hold([f'F{i}'], 0xCB, 0x28D), want)
    check('left Alt = C=', hold(['LAlt'], 0x28D), '02')
    check('Ctrl', hold(['LCtrl'], 0x28D), '04')
    poke(0xC6, 0)
    check('Esc (matrix)', hold(['Esc'], 0xCB), '3F')
    time.sleep(.4)
    check('Esc = RUN/STOP breaks a program', 'BREAK IN 10' in text(0x400, 400), True)
    press('Esc')
    time.sleep(.15)
    tap('PgUp')
    release('Esc')
    time.sleep(.6)
    t = text(0x400, 400)
    check('Esc+Page Up: break gone, READY there', ('BREAK' in t, 'READY' in t), (False, True))


def modes():
    mod('K')
    check('Mod+K', 'Keys: position' in title(), True)
    check('position mode: A stays pressed', hold(['A'], 0xCB, 0xCB, 0xCB), '0A 0A 0A')
    check('and is released', steady(0xCB), '40')
    clear()
    type_('YZ')
    time.sleep(.2)
    check('position mode: Y and Z follow the place', text(0x400, 3), 'ZY ')
    clear()
    mod('K')
    check('Mod+K again', 'Keys: character' in title(), True)
    mod('J')
    for name, bit in LINES:
        check(f'keyboard joystick, port 2, {name}', hold([name], 0xDC00), f'{0x7F - bit:02X}')
    check('up, right and fire', hold(['Up', 'Right', 'LCtrl'], 0xDC00), '66')
    mod('P')
    for name, bit in LINES:
        check(f'keyboard joystick, port 1, {name}', hold([name], 0xDC01), f'{0xFF - bit:02X}')
    mod('P')
    mod('J')
    check('Mod+J again', 'keys off' in title(), True)


def pad():
    a, x, start = 0x130, 0x133, 0x13B
    stick, trigger = (-32768, 32767), (0, 255)
    p = Input('Microsoft X-Box 360 pad', keys=(a, 0x131, x, 0x134, 0x136, 0x137, 0x13A, start, 0x13C, 0x13D, 0x13E),
              axes=((0, *stick), (1, *stick), (2, *trigger), (3, *stick), (4, *stick), (5, *trigger), (16, -1, 1), (17, -1, 1)),
              ids=(3, 0x45E, 0x28E, 0x114))

    def push(kind, code, value, addr):
        guard()
        p.send(kind, code, value)
        time.sleep(.25)
        v = steady(addr)
        p.send(kind, code, 0)
        time.sleep(.2)
        return v

    try:
        time.sleep(2)
        check('gamepad found', 'pad→2' in title(), True)
        for name, axis, value, bit in (('d-pad up', 17, -1, 1), ('d-pad down', 17, 1, 2), ('d-pad left', 16, -1, 4),
                                       ('d-pad right', 16, 1, 8), ('stick up', 1, -32768, 1), ('stick down', 1, 32767, 2),
                                       ('stick left', 0, -32768, 4), ('stick right', 0, 32767, 8)):
            check(f'gamepad {name}', push(EV_ABS, axis, value, 0xDC00), f'{0x7F - bit:02X}')
        check('gamepad A = fire', push(EV_KEY, a, 1, 0xDC00), '6F')
        check('gamepad X = Space (matrix)', push(EV_KEY, x, 1, 0xCB), '3C')
        check('gamepad Menu = RUN/STOP (matrix)', push(EV_KEY, start, 1, 0xCB), '3F')
        mod('P')
        check('gamepad A on port 1 after Mod+P', push(EV_KEY, a, 1, 0xDC01), 'EF')
        mod('P')
    finally:
        p.close()
    time.sleep(1)
    check('gamepad gone', 'no pad' in title(), True)


def menu():
    type_('HI')
    mod('R')
    time.sleep(1.3)
    check('one Mod+R does not reset', text(0x400, 2), 'HI')
    mod('U')
    time.sleep(.7)
    type_('S')
    mod('U')
    time.sleep(.7)
    type_('A')
    time.sleep(.3)
    check('the menu takes the keys while it is open', text(0x400, 4), 'HIA ')
    tap('LCtrl', 'LShift', 'R')
    tap('LCtrl', 'LShift', 'R')
    time.sleep(3.5)
    t = text(0x400, 240)
    check('two Mod+R reset', ('HIA' in t, 'BYTES FREE' in t), (False, True))


def mouse():
    def move(axis, step):
        for _ in range(5):
            pointer.send(EV_REL, axis, step)
            time.sleep(.03)
        time.sleep(.3)
        return steady(0xD419), steady(0xD41A)

    mod('L')
    check('Mod+L', 'Mouse: captured' in title(), True)
    move(0, 2)  # the first motion only sets the start
    a, b, c = move(1, 2), move(0, 4), move(1, 4)
    check('mouse right moves x only', (a[0] != b[0], a[1] == b[1]), (True, True))
    check('mouse down moves y only', (b[0] == c[0], b[1] != c[1]), (True, True))
    for label, button, want in (('left button = fire', 0x110, 'EF'), ('right button = up', 0x111, 'FE')):
        guard()
        pointer.send(EV_KEY, button, 1)
        time.sleep(.2)
        got = steady(0xDC01)
        pointer.send(EV_KEY, button, 0)
        time.sleep(.2)
        check(label, got, want)
    mod('L')
    check('Mod+L again', 'Mouse: free' in title(), True)


def session():
    """Joins the user's GNOME session; ssh starts outside of it."""
    run = f'/run/user/{os.getuid()}'
    auth = sorted(glob.glob(f'{run}/.mutter-Xwaylandauth.*'), key=os.path.getmtime)
    if not auth:
        raise Stop('no GNOME session on Wayland: log in on the desktop')
    os.environ.update(XDG_RUNTIME_DIR=run, DBUS_SESSION_BUS_ADDRESS=f'unix:path={run}/bus', WAYLAND_DISPLAY='wayland-0',
                      DISPLAY=':0', XAUTHORITY=auth[-1])
    if 'LockedHint=yes' in ''.join(
            output('loginctl', 'show-session', s, '-p', 'LockedHint')
            for s in output('loginctl', 'show-user', str(os.getuid()), '-p', 'Sessions', '--value').split()):
        raise Stop('the desktop is locked')
    if not os.access('/dev/uinput', os.W_OK):
        raise Stop('no access to /dev/uinput: sudo setfacl -m u:$USER:rw /dev/uinput')


window = keyboard = pointer = sources = None
try:
    session()
    sources = output('gsettings', 'get', *SOURCES).strip()
    keyboard = Input('c64u test keyboard', keys=range(1, 128))
    pointer = Input('c64u test mouse', keys=(0x110, 0x111, 0x112), rels=(0, 1, 8))
    layout('de')
    log = open(f'{HERE}/window.log', 'w')
    window = subprocess.Popen([f'{HERE}/c64u', '--host', DEVICE, '--no-color', 'streams', 'listen', 'video'], stdout=log, stderr=log)
    for _ in range(40):
        time.sleep(.25)
        if title().startswith('C64 Ultimate'):
            break
    time.sleep(1)
    clear()
    type_('A')
    time.sleep(.2)
    if text(0x400, 1) != 'A':
        raise Stop('a typed A does not arrive: is the C64 at the BASIC prompt?')
    for test in TESTS:
        clear()
        globals()[test]()
    clear()
    tap('LAlt', 'F4')
except Stop as e:
    fails += 1
    print('FAIL', e)
finally:
    if window:
        try:
            window.wait(5)
        except subprocess.TimeoutExpired:
            subprocess.run(['pkill', '-P', str(window.pid)])
            window.kill()
            fails += 1
            print('FAIL the window did not close')
    if sources:
        subprocess.run(['gsettings', 'set', *SOURCES, sources])
    for dev in (keyboard, pointer):
        if dev:
            dev.close()
print(fails, 'failed')
sys.exit(1 if fails else 0)
