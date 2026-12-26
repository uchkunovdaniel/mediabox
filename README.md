# Media Box

A TV home screen for an old laptop. Runs on lightweight Linux or on Windows.

![The Media Box home screen in its dark theme](preview.png)

**Building one from scratch? Follow [the step-by-step guide](BUILDING.md).** The `MediaBox` folder mentioned below is inside **[MediaBox.zip](https://github.com/uchkunovdaniel/mediabox/releases/latest/download/MediaBox.zip)**.

Netflix, HBO Max, SkyShowtime and the rest open full screen as their own websites, because none of them makes a real Linux app. You stay signed in between uses.

## Linux (recommended for an old laptop)

You need a 64-bit laptop, a USB stick of 8 GB or more, and an internet connection.

**1. Make the USB stick.** Download [Debian 13 with Xfce](https://www.debian.org/CD/live/) (choose **Live Xfce**; GNOME works too) and write it to the stick with [balenaEtcher](https://etcher.balena.io). This erases the stick.

**2. Try your services before you erase anything.** Start the laptop from the stick (usually F12, F2 or Esc at power-on). Connect to Wi-Fi, install Google Chrome from google.com/chrome, and play something on Netflix, HBO Max and **SkyShowtime**. HBO Max and SkyShowtime don't list Linux as supported, so this is the moment to find out. If one you need won't play, use Windows instead.

**3. Install Debian** with the icon on its desktop. This erases the laptop, so copy off anything you want to keep first.

**4. Install Media Box.** Copy the `MediaBox` folder to the laptop, open a terminal in its `linux` folder, and run:

    sudo bash install.sh

Add `--with-youtube-tv` to get VacuumTube, an unofficial app with YouTube's real TV interface. Restart, and the laptop starts straight into Media Box.

The laptop signs in without a password, so anyone who can reach it can use your streaming accounts. Use `--no-autologin` if that matters.

**Back to the normal desktop:** press Ctrl+Alt+Backspace, then pick Xfce or GNOME at the sign-in screen. To remove Media Box, run `sudo bash uninstall.sh`.

## Windows 10 or 11

Copy the `MediaBox` folder to the laptop, open PowerShell in its `windows` folder, and run:

    powershell -ExecutionPolicy Bypass -File install.ps1

It opens at every sign-in; add `-NoAutostart` to stop that. Windows may warn that the program is from an unknown publisher, because it isn't signed. `uninstall.ps1` removes it.

## Controls

| Press | To |
|---|---|
| Arrows, Enter | Move and open |
| F1, Ctrl+Alt+H, or Home on a remote | Close the app and go home |
| Up from the top row | Reach the clock menu: appearance, sleep, restart, shut down |
| Volume keys | Change the volume |
| Ctrl+Alt+S (Linux) | Choose the sound output |

A gamepad works on the home screen. The streaming sites are made for a mouse, so get an air mouse remote or a small keyboard with a touchpad.

## Appearance

Media Box starts in the dark theme. Choose **Appearance** in the clock menu to switch between Dark, Light and Automatic (dark from 5 pm to 9 am).

## Add, remove or reorder apps

Edit `apps.json`, then restart Media Box:

- Linux: `~/.config/mediabox/apps.json`
- Windows: `%APPDATA%\mediabox\apps.json`

The first five apps sit in the dock. A new one needs only this:

    { "id": "plex", "name": "Plex", "url": "https://app.plex.tv" }

To give an app different colours in the dark theme, add `"dark": { "color": "#fff", "background": "#111" }`.

For your own artwork, put a 16:9 picture in the `art` folder beside that file and add `"image": "plex.png"`. To open an installed program instead of a website, use `"command": ["program", "option"]`.

## Licence

[MIT](LICENSE). You can use, change and share the code.

## Names and logos

Media Box is not connected to Netflix, HBO Max, SkyShowtime or any other service it opens. Their names belong to their owners. You need your own subscriptions.
