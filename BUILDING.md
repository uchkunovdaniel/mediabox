# Build your own Media Box

This guide goes from an old laptop to a TV box, starting with the source code. To skip building, download [MediaBox.zip](https://github.com/uchkunovdaniel/mediabox/releases/latest/download/MediaBox.zip), unzip it, and go to [step 2](#2-make-a-linux-usb-stick).

> **Before you start:** the installer has been tested on clean Debian 13 and Ubuntu 24.04 systems, and the home screen on a virtual display. It has not been tested on every laptop, or with paid streaming accounts. Step 3 lets you check your services before you erase anything.

## What you need

| Item | Notes |
|---|---|
| Old laptop | 64-bit Intel or AMD processor |
| HDMI cable and a TV | Or an adapter, if the laptop has another video port |
| USB stick, 8 GB or more | It will be erased |
| Air mouse remote, or a small keyboard with a touchpad | Streaming sites are made for a mouse |
| Another computer | To build Media Box and make the USB stick |

## 1. Build the software

Install [Git](https://git-scm.com/downloads) and [Go](https://go.dev/dl/) 1.24 or newer. On Debian or Ubuntu, `sudo apt install git golang-go` is enough: Go fetches a newer version of itself if it needs one.

    git clone https://github.com/uchkunovdaniel/mediabox.git
    cd mediabox
    bash build.sh

On Windows, run these in Git Bash, which comes with Git.

You now have `dist/MediaBox`, with a `linux` and a `windows` folder inside. One build makes both, whichever computer you use. Copy `MediaBox` to a second USB stick, or anywhere the laptop can download it from.

**Prefer to keep Windows on the laptop?** Follow the Windows section of the [README](README.md#windows-10-or-11), then go to step 6.

## 2. Make a Linux USB stick

1. Download [Debian 13 with Xfce](https://www.debian.org/CD/live/). Choose **Live Xfce**, about 4 GB. Debian is light, stable and free. Already have the GNOME version? That works too, so there's no need to download it again.
2. Write it to the stick with [balenaEtcher](https://etcher.balena.io).

## 3. Test your services first

1. Put the stick in the laptop, turn it on, and open the boot menu. The key is usually F12, F9, F2 or Esc.
2. Choose the USB stick. Choose the **Live system** entry. Debian starts without changing anything on the laptop. If it asks for a password, it's `live`.
3. Connect to Wi-Fi and install [Google Chrome](https://www.google.com/chrome/).
4. Sign in to each service you pay for and **play something**.

HBO Max and SkyShowtime don't list Linux as supported. If one you need won't play, stop here and use Windows.

## 4. Install Debian

**This erases the laptop.** Copy off anything you want to keep.

1. Open **Install Debian** on the desktop and follow the steps.
2. Restart, take out the stick, and sign in.
3. Connect to Wi-Fi.
4. Open a terminal and install the latest updates: `sudo apt update && sudo apt full-upgrade`.

## 5. Install Media Box

The quick way is to let the laptop download the latest release. Open a terminal and run:

    wget https://github.com/uchkunovdaniel/mediabox/releases/latest/download/mediabox-setup
    sudo bash mediabox-setup

To use your own build instead, copy the `MediaBox` folder to the laptop, open a terminal in its `linux` folder, and run `sudo bash install.sh`. Both take the same options:

| Option | What it does |
|---|---|
| `--with-youtube-tv` | Adds VacuumTube, an unofficial app with YouTube's TV interface |
| `--desktop-app` | Installs Media Box as a normal app in your app menu. The laptop starts as usual |
| `--stay-awake` | The laptop never sleeps, even with the lid closed. `--allow-sleep` undoes it |
| `--no-autologin` | Asks for your password at start-up. Without this, anyone at the laptop can use your accounts |

Without `--desktop-app`, it installs Chrome and a small window manager, and makes the laptop start straight into Media Box. Your normal desktop stays available.

On GNOME, it also changes the sign-in screen from GDM to LightDM, which Media Box uses to start by itself. `uninstall.sh` changes it back.

If it warns that a Wi-Fi password is saved only for your desktop, follow the steps it shows before you restart. Otherwise Media Box would start without internet.

With `--desktop-app`, you can skip the restart: open Media Box from your app menu. Services open in their own window, and closing it brings you back. To use a key instead, open your desktop's keyboard settings and add a shortcut, such as F9, for the command `mediabox home`. To switch later, run the installer again with or without the option, then restart.

**To update later**, choose **Update** at the top of the clock menu when it appears, or run `sudo mediabox-setup --update` and restart. It downloads only Media Box, about 4 MB, and keeps your set-up. Chrome and Debian update with `sudo apt update && sudo apt full-upgrade`. To remove Media Box, run `sudo mediabox-setup --uninstall`.

## 6. Connect the TV

1. Plug in the HDMI cable, then restart: `sudo reboot`.
2. Media Box should appear on the TV, with sound through the TV.
3. Open each service once and sign in. It stays signed in.
4. Press F9, or Home on the remote, to come back.

Closing the lid doesn't turn the laptop off. Leave space around it so it can cool.

## 7. Use your iPhone as the remote

You need a Mac with Xcode and a free Apple Account. The iPhone needs iOS 18 or later, on the same Wi-Fi as the laptop.

1. Download this project (**Code**, then **Download ZIP**) and open `ios/MediaBoxRemote.xcodeproj`.
2. Connect the iPhone with a cable. On the iPhone, turn on **Settings > Privacy & Security > Developer Mode**.
3. In Xcode, select **MediaBoxRemote** at the top of the file list, open **Signing & Capabilities**, and choose your name under **Team**. Do the same for **Share**, which puts Media Box in the Share menu. If Xcode says the bundle identifier is taken, change it to something of your own.
4. Choose your iPhone at the top of the window and press **Run**. The first time, the iPhone asks you to trust your account in **Settings > General > VPN & Device Management**.
5. On the TV, open the clock menu and choose **Phone Remote**. Point the iPhone's Camera at the code, tap the link, then **Pair**. Allow access to devices on your network when asked.

With a free account the app stops opening after 7 days. Press **Run** again to renew it; you stay paired.

On Windows, allow Media Box through the firewall on private networks when Windows asks. On a Linux desktop that uses Wayland, such as GNOME, the keyboard can only type the letters on a US keyboard. The full-screen TV version types any letter.

## If something goes wrong

| Problem | Try this |
|---|---|
| "SSL peer certificate … was not OK" when installing | The laptop's clock is probably wrong. Set it, for example `sudo date -s "2026-12-31 18:30"`, then run the installer again |
| No sound on the TV | In the clock menu, open **Settings > Sound** and choose the TV. If it isn't there, press Ctrl+Alt+S, open **Configuration**, and choose an HDMI output |
| Picture only on the laptop | Check that the TV is on and the right input is chosen, then unplug the cable and plug it in again |
| Picture only on the TV | This is normal: it's lighter for an old laptop. To use both, open **Settings > Picture** and turn on **Laptop Screen** |
| A video won't play | Update Chrome from the normal desktop. If it still fails, the service may block Linux |
| "This system signs in with gdm3" | You have version 0.1.2 or older. Download the [latest one](https://github.com/uchkunovdaniel/mediabox/releases/latest), which handles GNOME |
| No internet in Media Box | In the clock menu, open **Settings > Wi-Fi** and join your network |
| Video stutters | Close the app, open **Settings > Picture** and choose 720p |
| Media Box isn't in the iPhone's Share menu | In the Share menu, tap **More** and turn it on. If you had the app before 0.1.14, install the new version and open it once |
| The iPhone can't find Media Box | Check that both are on the same Wi-Fi, not a guest network. On the iPhone, turn on **Settings > Privacy & Security > Local Network** for Media Box. If you use a firewall, allow port 47801 |
| The iPhone opens apps but can't move the pointer | Run the Media Box installer again, then restart |
| "apps.json has a mistake" | Check for a missing comma or quote. The standard apps show until it's fixed |
| You need the normal desktop | In the clock menu, choose **Exit to Desktop**. If the menu doesn't open, press Ctrl+Alt+Backspace and choose Xfce or GNOME at the sign-in screen |

## How it works

Media Box is one small Go program with no outside libraries.

- It serves the home screen to a full-screen Chrome window, at an address only the laptop itself can reach.
- Choosing a tile opens that service in a second Chrome window. Going home closes it, so only one app uses memory at a time.
- The phone remote is a separate, encrypted connection on port 47801. It opens only when you choose Phone Remote or have a paired phone. The code on the TV carries the box's certificate fingerprint and a one-time key.
- Twice a day at most, it asks GitHub for the newest version number. Installing it is up to you.
- Software Update may start one fixed system job without a password, and nothing else. The TV version may also save Wi-Fi networks.
- Changes made on screen go in `layout.json`, `tv.conf` and `settings.json`, next to `apps.json`, which Media Box never rewrites.
- Requests to open apps or shut down need a special header, so a website you visit can't control the box.

| File | Purpose |
|---|---|
| `apps.json` | The standard list of apps |
| `ui/` | The home screen: layout and animation |
| `ui/posters.js` | The poster drawings for Dark, Light and Automatic |
| `ui/logos.js` | The services' logos |
| `ui/themes.js`, `ui/themes.css`, `ui/fonts/` | Big Type, The Shelf, The Tuner and Colour Wall |
| `ui/pages.js`, `ui/saver.js` | The menu's pages, the on-screen keyboard and the screensaver |
| `main.go`, `server.go` | Start-up and the local server |
| `browser.go` | Finding Chrome or Edge, opening and closing apps |
| `config.go` | Reading and checking `apps.json` |
| `layout.go` | Arrange Apps: order, names, hidden apps and added websites |
| `tv.go` | Wi-Fi, sound and picture settings (Linux) |
| `update.go`, `tools.go`, `photos.go` | Software Update, Terminal and Exit to Desktop, and the screensaver's pictures |
| `installed.go` | Finding web apps installed from Chrome (Linux) |
| `linux/mediabox-setup` | Downloads a release, then installs, updates or removes it |
| `VERSION` | The version number. Releases are tagged with it, with a `v` in front |
| `remote.go`, `qr.go` | Pairing and talking to the iPhone app |
| `input_linux.go`, `input_windows.go` | The virtual keyboard and mouse |
| `ios/` | The iPhone remote. `project.yml` makes the Xcode project with XcodeGen |
| `system_unix.go`, `system_windows.go` | Power controls, and the Home key on Windows |
| `linux/`, `windows/` | Installers and session files |

## Working on the code

Run the home screen in any browser, with its own settings folder:

    go run . -no-browser -config ./dev-config

Then open <http://127.0.0.1:47800>. Add `?theme=light` to preview a theme. The others are `dark`, `auto`, `type`, `shelf`, `tuner` and `wall`. Choosing a tile here opens a real full-screen browser window.

Run the tests:

    go test ./...
    bash linux_test.sh
