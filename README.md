# Media Box

A TV home screen for an old laptop. Runs on lightweight Linux or on Windows.

![The Media Box home screen in its dark theme](preview.png)

**Building one from scratch? Follow [the step-by-step guide](BUILDING.md).** On Linux, one script downloads and installs everything. For Windows, get **[MediaBox.zip](https://github.com/uchkunovdaniel/mediabox/releases/latest/download/MediaBox.zip)**.

Netflix, HBO Max, SkyShowtime and the rest open full screen as their own websites, because none of them makes a real Linux app. You stay signed in between uses.

## Linux (recommended for an old laptop)

You need a 64-bit laptop, a USB stick of 8 GB or more, and an internet connection.

**1. Make the USB stick.** Download [Debian 13 with Xfce](https://www.debian.org/CD/live/) (choose **Live Xfce**; GNOME works too) and write it to the stick with [balenaEtcher](https://etcher.balena.io). This erases the stick.

**2. Try your services before you erase anything.** Start the laptop from the stick (usually F12, F2 or Esc at power-on). Connect to Wi-Fi, install Google Chrome from google.com/chrome, and play something on Netflix, HBO Max and **SkyShowtime**. HBO Max and SkyShowtime don't list Linux as supported, so this is the moment to find out. If one you need won't play, use Windows instead.

**3. Install Debian** with the icon on its desktop. This erases the laptop, so copy off anything you want to keep first.

**4. Install Media Box.** Open a terminal on the laptop and run:

    wget https://github.com/uchkunovdaniel/mediabox/releases/latest/download/mediabox-setup
    sudo bash mediabox-setup

Add `--with-youtube-tv` to get VacuumTube, an unofficial app with YouTube's real TV interface. Restart, and the laptop starts straight into Media Box.

The laptop signs in without a password, so anyone who can reach it can use your streaming accounts. Use `--no-autologin` if that matters.

**Back to the normal desktop:** open the clock menu and choose **Exit to Desktop**. Log out of the desktop to return to Media Box. To remove Media Box, run `sudo mediabox-setup --uninstall`.

**Update to a new version:** when there is one, **Update** appears at the top of the clock menu. Choose it and Media Box updates itself, then starts again. Your set-up, apps and sign-ins are kept.

Version 0.1.13 and older don't have this yet. Run this once, then restart:

    sudo mediabox-setup --update

If that command isn't found, you have version 0.1.8 or older. Download the script as in step 4, then run `sudo bash mediabox-setup --update` once.

### Install it as a normal app instead

If you also use the laptop as a normal computer, run this instead:

    sudo bash mediabox-setup --desktop-app

Media Box appears in your app menu with its own icon and opens in a window. The laptop starts as usual, and your sign-in screen and lid settings stay as they are. Services open in their own window: close it to come back. To use a key instead, open your desktop's keyboard settings and add a shortcut, such as F9, for the command `mediabox home`.

To switch either way later, run `sudo mediabox-setup` with or without `--desktop-app`, then restart. Your apps and sign-ins are kept.

### Keep the laptop awake

    sudo mediabox-setup --update --stay-awake

The laptop then never sleeps, also with the lid closed, and Sleep disappears from the menu. Updates keep this choice, and `--allow-sleep` undoes it. The screen still turns off when nothing is playing. Keep the laptop plugged in: on battery it runs until it's empty.

## Windows 10 or 11

Copy the `MediaBox` folder to the laptop, open PowerShell in its `windows` folder, and run:

    powershell -ExecutionPolicy Bypass -File install.ps1

It opens at every sign-in; add `-NoAutostart` to stop that. Windows may warn that the program is from an unknown publisher, because it isn't signed. `uninstall.ps1` removes it.

## Controls

| Press | To |
|---|---|
| Arrows, Enter | Move and open |
| F9, Ctrl+Alt+H, or Home on a remote | Close the app and go home (in the Linux desktop app, close the window, or add your own key) |
| Up from the top row | Reach the clock menu: appearance, apps, settings, sleep, restart, shut down |
| Volume keys | Change the volume |
| Ctrl+Alt+S (Linux) | Choose the sound output |

A gamepad works on the home screen. The streaming sites are made for a mouse, so get an air mouse remote or a small keyboard with a touchpad.

## iPhone remote

The app in the `ios` folder turns an iPhone into the remote: arrows, a trackpad, a keyboard for searching and signing in, your apps, volume and power. It isn't in the App Store, so you put it on your phone from a Mac with Xcode. The [build guide](BUILDING.md#7-use-your-iphone-as-the-remote) shows how.

**Send a page to the TV:** in Safari or another app, tap Share and choose **Media Box**. The page opens on the TV. If you have its service on the home screen, it opens there with your sign-in.

To pair, open the clock menu on the TV, choose **Phone Remote**, and point the iPhone's Camera at the code.

Media Box doesn't listen on your network until you do this. The connection is encrypted, each code works once, and only paired phones are let in. **Forget Paired Phone** on the same page removes them. A paired phone can control the laptop like a keyboard and mouse, so only pair phones you trust.

## Appearance

Media Box starts in the dark theme. Every app has its own poster and logo, which fill the screen as you reach it, and your first twelve apps fit below it. To change the theme, open the clock menu, choose **Appearance**, and pick from the list. The menu stays open so you can try a few, and your choice is remembered.

- **Dark**, **Light** and **Automatic** (dark from 5 pm to 9 am)
- **Big Type**: one app at a time, its name as wide as the screen
- **The Shelf**: apps are cases on a shelf, and the one you pick slides out
- **The Tuner**: turn a dial to choose, and read the time in the speaker holes
- **Colour Wall**: blocks of colour that grow when you reach them

![Big Type, The Shelf, The Tuner and Colour Wall](themes.png)

## Settings

Open the clock menu and choose **Settings**:

- **Wi-Fi**: join a network, with an on-screen keyboard for the password
- **Sound**: the volume, and which output plays
- **Picture**: the screen size. A new size goes back by itself unless you keep it. **Laptop Screen** shows the same picture on the laptop; it's off when a TV is connected unless you turn it on
- **Screensaver**: drawn landscapes or your own pictures with the clock. It starts after 5 minutes on the home screen, never during an app. Your own go in the Pictures folder
- **Software Update**: check for a new version
- **Terminal**: a full-screen command line

Wi-Fi, Sound, Picture and Terminal are only in the full-screen TV version on Linux.

## Add, remove or reorder apps

Open the clock menu and choose **Arrange Apps**. Pick an app to move, rename or hide it, or choose **Add a Website**. Nothing needs a restart.

For colours, pictures and installed programs, edit `apps.json`, then restart Media Box:

- Linux: `~/.config/mediabox/apps.json`
- Windows: `%APPDATA%\mediabox\apps.json`

Apps show in the order you list them, six to a row, until you move them on screen. A new one needs only this:

    { "id": "plex", "name": "Plex", "url": "https://app.plex.tv" }

It gets a simple poster of its own. To choose the colour, add `"background": "#0c2c74"`, and `"color": "#fff"` for the text. For different ones in the dark theme, add `"dark": { "color": "#fff", "background": "#333" }`. Big Type, The Shelf and Colour Wall take the first `#` colour in `background` for apps you add; the standard apps have their own colours there.

For your own artwork, put a 16:9 picture in the `art` folder beside that file and add `"image": "plex.png"`. Pictures show in Dark, Light and Automatic. To open an installed program instead of a website, use `"command": ["program", "option"]`.

### Web apps installed from Chrome

On Linux, web apps you install in Chrome appear on the home screen by themselves, with their own icons:

1. Open **Browser** on the home screen and go to the site.
2. In Chrome's ⋮ menu, choose **Cast, Save and Share**, then **Install page as app**.
3. Press Home. The app is after the others.

Uninstall it in Chrome to remove it. An app with the same name as one in `apps.json` isn't shown twice. To turn this off, add `"installedApps": false,` before `"apps"` in `apps.json`.

## Licence

[MIT](LICENSE). You can use, change and share the code. The bundled fonts have their own open licence, the [SIL Open Font License](ui/fonts/LICENSES.txt).

## Names and logos

Media Box and its iPhone app are not connected to Netflix, HBO Max, SkyShowtime or any other service it opens. Their names and logos are trademarks of their owners and are not covered by the MIT licence. The logo drawings come from [Wikimedia Commons](https://commons.wikimedia.org). You need your own subscriptions.
