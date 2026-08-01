# Tonight: Termux + Acode setup (low-typing)

## 1. In Termux, get storage + basic tools
```
termux-setup-storage
pkg update -y
pkg install -y git openssh
```
(Skip `pkg install golang` tonight unless your connection is solid — it's a
~100MB download. Not needed until you're ready to `go build`.)

## 2. Get these files onto your phone
Download the files I gave you (browser downloads go to your phone's
Downloads folder). Then in Termux:
```
mkdir -p ~/port-semver-go
cp -r ~/storage/downloads/port-semver-go/* ~/port-semver-go/
cd ~/port-semver-go
git init
git add .
git commit -m "scaffold: initial Go semver port skeleton"
```

## 3. Push to GitHub
Easiest on-device: create the empty repo on github.com in your phone
browser first (name it, don't initialize with README), then:
```
git remote add origin https://github.com/<you>/port-semver-go.git
git branch -M main
git push -u origin main
```
It'll prompt for a username + a Personal Access Token as the password
(GitHub removed plain password auth). Generate a token at
github.com/settings/tokens (classic, `repo` scope) — do this once, it's
mostly tapping, not typing.

## 4. Wire up Acode for comfortable editing (optional but recommended)
Acode can't see Termux's private files directly (Android sandboxing), so
bridge them over SFTP:
```
sshd
passwd          # set a password for the ssh session
whoami          # note this username
```
In Acode: Settings → new folder source → SFTP →
- Host: `127.0.0.1`
- Port: `8022`
- Username: (from `whoami`)
- Password: (what you set)
- Path: `/data/data/com.termux/files/home/port-semver-go`

Now you can edit files in Acode's proper editor (syntax highlighting, no
vim modal-editing pain) while Termux stays open in another window for git
commands.

## 5. Tonight's actual todo (no compiler needed)
- [ ] Get the repo pushed to GitHub (above)
- [ ] Clone the ORIGINAL python-semver repo too, hash its test dir untouched:
  ```
  git clone https://github.com/python-semver/python-semver.git original
  find original/tests -type f | sort | xargs sha256sum | sha256sum
  ```
  Paste that hash + today's date into README.md's "hash" section — this is
  your proof you never touched their tests.
- [ ] Fill in the TODOs in DECISIONS.md and README.md as far as you can
      reason through them from the spec (don't need a compiler for this)
- [ ] Skim `original/src/semver/version.py` on your phone to see the exact
      function list you're committing to port — note anything you're
      cutting from scope in DECISIONS.md now, while it's fresh

Tomorrow on the PC: `pkg install golang` isn't needed there — just
`apt install golang-go`, then `go build && go test ./...`, then run the
fuzz harness and start fixing whatever it finds.
