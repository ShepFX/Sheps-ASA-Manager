# Shep's ASA Manager

Run ARK: Survival Ascended servers on Windows or Linux from your browser. It is one small program with nothing else to install on Windows.

![The live player map, with three players on The Island](docs/map.webp)

- **Servers**: downloads the ARK server from Steam for you, in the stable or the experimental (public test) version. Install, start, stop, update and watch several servers, with a live console.
- **Admin panel**: message, kick, ban and promote players, set the time of day, replace wild creatures, and manage admins and the whitelist, all with buttons.
- **Players**: see who has played, when and for how long, and ban or whitelist them even when they are offline.
- **Settings**: 130+ game settings with plain descriptions and search, plus direct editing of both INI files. Start from a ready-made setup, or copy a server's setup to others.
- **Clusters**: link servers so players can travel between maps with their characters, creatures and items. Chat can be shared too.
- **Mods**: search CurseForge or paste mod IDs, set the load order, and restart when a mod updates.
- **Creatures**: add creatures from other maps to a map, one at a time or all at once.
- **Player map**: watch where players are in any browser on your network, with zoom and one tab per server.
- **Schedule**: restarts, updates, backups, world saves, messages, commands, dino wipes and timed boosts, with countdown warnings in chat.
- **Safety**: backups with restore, and restart after a crash.
- **Webhooks**: tell Discord, or any other web address, when a server starts, stops, crashes or updates, when players join, leave or chat, and more. Each webhook picks its own events and servers.
- **Helpers**: give friends a login of their own that can only do what you allow, on the servers you choose.

![The admin panel](docs/admin.webp)

![Everyone who has played on a server](docs/players.webp)

![The list of servers](docs/servers.webp)

![Scheduled tasks](docs/schedule.webp)

It works on a phone too:

<p>
  <img src="docs/phone-overview.webp" width="19%" alt="A server's overview on a phone">
  <img src="docs/phone-map.webp" width="19%" alt="The player map on a phone">
  <img src="docs/phone-creatures.webp" width="19%" alt="Adding creatures from other maps">
  <img src="docs/phone-settings.webp" width="19%" alt="Game settings with descriptions">
  <img src="docs/phone-clusters.webp" width="19%" alt="Linking servers in a cluster">
</p>

## Status

This is an early version. Try it on a test server and keep a copy of any save you care about.

**Worked with a real ARK server** on Windows 11 (ARK 104.13, 25 and 26 December 2026): installing and checking the game through Steam, starting, restarting, stopping with a save and a backup, picking up a running server after the manager is reopened, restarting after a crash, chat, saving the world, replacing wild creatures, bans, including for someone offline or while the server is off, and, with a player in the game, the player list and history, kicking and joining again, and live positions on the player map, which move about every 20 seconds. All 35 creatures the picker offers turned up in The Island's save file after the wild creatures were replaced, though nobody has looked for them in the game yet.

**Not tried on a real server yet**: the whitelist and **Always let in** taking effect. The server fetches its admins from the manager and picks up changes while it runs, and the same kind of list, made by hand, gave a player their rights in game. Nobody has used admin commands from the manager's own list yet, and it isn't known if admins keep their rights while the manager is closed. Also not tried: restoring backups, clusters, the schedule, webhooks, helpers, the experimental version, mod search, adding creatures to maps other than The Island, and running the real server on Linux. These were only tested with a stand-in for the game server.

## Download

Get the newest version from [Releases](https://github.com/ShepFX/sheps-asa-manager/releases/latest):

- **Windows**: `sheps-asa-manager.exe`
- **Linux**: `sheps-asa-manager-linux`, and `sheps-asa-manager.service` if you want to run it as a service

There is nothing to install. The programs aren't signed, so Windows may say it protected your PC. If you downloaded the program from the page above, choose **More info**, then **Run anyway**.

## Windows

1. [Download the manager](#download) and run `sheps-asa-manager.exe`. Your browser opens at `http://localhost:8470`.
2. Choose **Add a server**, pick a map, then **Install**. The game server is a large download.
3. Forward the server's game port (UDP 7777 by default) on your router so people outside your network can join. If others on your own network can't join either, allow the same port in Windows Firewall.

## Linux

ARK has no Linux server, so the manager runs the Windows one through [GE-Proton](https://github.com/GloriousEggroll/proton-ge-custom), which it downloads and sets up itself. You need a 64-bit x86 machine and two packages:

```sh
sudo apt install lib32gcc-s1 xvfb     # Debian, Ubuntu
chmod +x sheps-asa-manager-linux
./sheps-asa-manager-linux
```

Run these in the folder with the [downloaded](#download) program. `xvfb` is only needed when the machine has no display. BattlEye does not work through Proton, so leave it off.

To run it as a service, put the program in `/opt/sheps-asa-manager`, create a user called `ark`, copy [`deploy/sheps-asa-manager.service`](deploy/sheps-asa-manager.service) to `/etc/systemd/system/`, then run `sudo systemctl enable --now sheps-asa-manager`.

## Opening it from another machine

By default the manager only answers the machine it runs on. To reach it from your network:

```sh
sheps-asa-manager -listen 0.0.0.0:8470
```

The first visit asks you to choose a password, using the setup code printed in the log. Traffic is plain HTTP, so use a VPN or an HTTPS proxy rather than opening the port to the internet.

## Stable and experimental versions

Choose the version when you add a server, or later under **Server setup**. **Stable** is the normal game. **Experimental** is ARK's public test version. Players need the same version in their own game, mods may not work, and a world saved there may not open in the stable version again. The manager makes a backup before it switches.

## Clusters

Under **Clusters**, pick the servers to link and what players can bring with them. Players then travel from an obelisk, a supply drop or a transmitter.

## Ready-made setups

**Game settings**, **Ready-made setups** has Relaxed PvE, Solo or a couple of players, Fast PvP and Standard ARK. A setup only fills in its settings, so you can look them over before you save. **Boosted weekend** doubles the main rates every weekend. **Copy to other servers** copies settings, mods, creatures, the schedule or the admin and whitelist to your other servers.

## Player history

The **Players** tab lists everyone who has joined while the manager was running. The history stays on your machine, and **Forget** deletes someone from it. A ban made while the server is off is sent when it starts, and is sent again if that player still gets in.

## Helpers

Under **Settings**, set a password for yourself and then add helpers. Each has a name, a password, a choice of servers and what they may do: start and stop, message and kick, ban and whitelist, or look after the world. Helpers never see passwords, settings, the console, backups or files. What they do is written in the server's log. They open the manager at the same address as you, so read [Opening it from another machine](#opening-it-from-another-machine) first.

## Creatures from other maps

In a server's **Creatures** tab, pick creatures or add them all. They appear after a restart and once the wild creatures have been replaced, which the **Admin** tab can do. It can take several minutes for them to appear. This was checked on The Island only, so on other maps add a few and look for them first.

## Player map

Turn it on in a server's **Map** tab and restart the server. The map then answers on its own address, such as `http://192.168.1.20:8471`, which is read only and gives no access to the manager. It only answers your local network unless you change that in **Settings**. Allow TCP port 8471 in the machine's firewall if other devices can't open it.

The game can't report positions by itself, so this loads the free [ASA Companion Tracker](https://www.curseforge.com/ark-survival-ascended/mods/asa-companion-tracker) mod by its CurseForge ID, and the manager receives what it sends. Players download the mod when they join. The map pictures are Studio Wildcard's artwork; the manager downloads the ones you view from the [mod's repository](https://github.com/Shinygati/ASA-Companion-Tracker) instead of including them.

## Mod search

CurseForge requires each person to use their own API key. Get one free from the [CurseForge console](https://console.curseforge.com/) and paste it in **Settings**. Without a key you can still add mods by ID.

## Webhooks

![A webhook's settings](docs/webhooks.webp)

Add them under **Settings**. For Discord, copy the address from the channel's settings under **Integrations**, **Webhooks**, then press **Send a test**. A Discord address gets a formatted message. Any other address gets a JSON `POST`:

```json
{
  "event": "join",
  "title": "Anna joined",
  "text": "",
  "player": "Anna",
  "playersOnline": 3,
  "server": { "id": "59dc0cbbdeb4194f", "name": "Shep Island", "map": "TheIsland_WP" },
  "time": "2026-12-25T01:30:00Z"
}
```

`event` is one of `start`, `stop`, `crash`, `update`, `backup`, `backup-failed`, `join`, `leave`, `chat`, `admin` or `test`. For `chat`, `text` is the message. A test has no server.

## New versions of the manager

The manager asks GitHub twice a day whether a newer release is out and shows a link when there is one. It never installs anything by itself. You can turn this off in **Settings**.

## Good to know

- Bans work straight away. The whitelist and **Always let in** apply after the server restarts.
- The game fetches its admins from the manager about 45 seconds after it starts and every 10 minutes after that, so keep the manager open while you change them. If someone's rights are missing, `enablecheats` followed by the admin password in the game's console works without the manager.
- If you had your own `AdminListURL`, it is used until you add an admin in the manager.
- Each server can have its own picture in this app, chosen under **Server setup**. Without one it shows letters from its map's name.
- Closing the manager does not stop your game servers. They are picked up again the next time it starts.
- Game settings are changed in the manager and written to the game when a server starts. Use **Import from game folder** to bring in files you edited by hand.
- Everything is stored in `%LOCALAPPDATA%\ShepsASAManager` on Windows and `~/.local/share/sheps-asa-manager` on Linux. Use `-data` for another folder.

## Building

Needs Go 1.27 and Node 22.

```sh
cd web && npm ci && npm run build && cd ..
go build .
```

`test/fakeark` is a stand-in for the game server, for trying the manager without the full download.

## Licence

[MIT](LICENSE): use, change and share it, as long as you keep the copyright notice. The programs include other people's work, listed with its licences in [`licences.txt`](web/public/licences.txt) and under **Settings**. Update that file when you add or update a dependency.

ARK and its map pictures belong to Studio Wildcard and aren't covered by this licence. This is a fan project with no connection to Studio Wildcard.
