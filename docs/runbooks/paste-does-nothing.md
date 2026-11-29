# Choosing a card copies it but does not paste it

## Symptom

Enter on a card hides the panel and puts the card on the clipboard, but nothing
is pasted into the app in front. The panel shows "Enter copies only. To paste,
choose Allow pasting… in the menu bar item and turn on wklejam."

## Cause

Pasting posts Cmd+V as a synthetic key event, which macOS allows only for apps
with Accessibility permission. Without it, wklejam falls back to copying.

The grant belongs to the app's code signature. wklejam is unsigned (ad-hoc
signed when built), so every new build or release has a new signature: System
Settings may still list wklejam as allowed while the running copy is not (to
verify).

When the app runs from a terminal (`make run`), macOS checks the terminal's
grant rather than wklejam's (to verify).

## Fix

1. Quit wklejam.
2. Open System Settings > Privacy & Security > Accessibility, select wklejam and
   remove it with the minus button.
3. Open wklejam again, choose Allow pasting… in its menu bar item, and turn
   wklejam on in the list that opens.

For `make run`, grant the terminal app instead, or run the bundle with
`open bin/Wklejam.app`.

## Verify

Press Cmd+Shift+V in TextEdit: the panel shows no hint, and Enter on a card
pastes it into the document.
