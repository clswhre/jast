# jast
jast [ Just Another Setup Tool ] - tool written in Go to setup newly downloaded Kali machine accordingly to template

## Requirements

- **Go** (building)
- **Ubuntu-based distro + XFCE (supposedly Kali)**

## Build

```bash
git clone https://github.com/<your-username>/jast.git
cd jast
go build -o jast .
```

## Configuration (`config.yaml`)

Create or edit `config.yaml` next to the binary:

```yaml
packages:
  - nmap
  - ffuf

wallpaper_url: "https://w.wallhaven.cc/full/vp/wallhaven-vp3ry8.png"
```

## Usage

With the default `config.yaml`:

```bash
./jast
```

Or with a custom config file:

```bash
./jast path/to/config.yaml
```

