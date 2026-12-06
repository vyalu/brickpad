#!/bin/sh
# «Геймпад для ПК» — кнопки приставки уходят по Wi-Fi на компьютер (BrickPad.exe).
cd "$(dirname "$0")"
APPDIR="$(pwd)"
export APPDIR
BIN=/tmp/brickpad-bin
mkdir -p "$BIN"
cp -f "$APPDIR/bin/brickpad" "$BIN/brickpad.new" && chmod 755 "$BIN/brickpad.new" && mv -f "$BIN/brickpad.new" "$BIN/brickpad"
unset LD_PRELOAD            # переводчик NextUI этой программе не нужен
touch /tmp/stay_alive       # не засыпать, пока играем
"$BIN/brickpad"
rm -f /tmp/stay_alive
