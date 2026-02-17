# 🎧 Auxcord

**Spotify from your terminal.** Search tracks, explore artists, browse albums, and discover similar music — all without leaving the command line.

![Go](https://img.shields.io/badge/Go-1.26-00ADD8?style=flat-square&logo=go&logoColor=white)
![Spotify](https://img.shields.io/badge/Spotify_API-1DB954?style=flat-square&logo=spotify&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)

---

## Features

- **Search** across tracks, artists, and albums in one command
- **Artist details** — genres, follower count, popularity, full discography
- **Album details** — release year, track count, complete tracklist
- **Track details** — duration, album, popularity, preview URL
- **Similar artists** — discover new music through genre-based matching
- **Spotify-themed UI** — green accent colors, popularity bars, styled panels

---

## Setup

### 1. Clone the repo

```bash
git clone https://github.com/TRINITY-21/auxcord.git
cd auxcord
```

### 2. Get Spotify API credentials (free)

1. Go to [developer.spotify.com/dashboard](https://developer.spotify.com/dashboard)
2. Create an app and copy your **Client ID** and **Client Secret**
3. Create a `.env` file:

```bash
cp .env.example .env
```

4. Paste your credentials:

```
SPOTIFY_CLIENT_ID=your_client_id
SPOTIFY_CLIENT_SECRET=your_client_secret
```

### 3. Build and run

```bash
go build -o auxcord .
./auxcord search "radiohead"
```

Or run directly:

```bash
go run main.go search "radiohead"
```

---

## Commands

### Search everything

```bash
./auxcord search "radiohead"
```

```
🔍 Searching for "radiohead"...

🎵 Tracks

  #    Title                 Artist       Album         Duration
  ────────────────────────────────────────────────────────────────
  1    Creep                 Radiohead    Pablo Honey   3:58  █████████░ 92
  2    Let Down              Radiohead    OK Computer   4:59  ████████░░ 89
  3    No Surprises          Radiohead    OK Computer   3:49  ████████░░ 87

🎤 Artists

  #    Name         Genres                    Followers   Popularity
  ──────────────────────────────────────────────────────────────────
  1    Radiohead    art rock, alternative     15.1M       ████████░░ 85

💿 Albums

  #    Album           Artist       Year    Tracks
  ─────────────────────────────────────────────────
  1    In Rainbows     Radiohead    2007    10
  2    OK Computer     Radiohead    1997    12
```

---

### Artist details

```bash
./auxcord artist "kendrick lamar"
```

```
  ╭───────────────────────────────────────╮
  │  Kendrick Lamar                       │
  │                                       │
  │  Genres: hip hop, west coast hip hop  │
  │  Followers: 46.5M                     │
  │  Popularity: ████████░░ 89            │
  ╰───────────────────────────────────────╯

💿 Albums

  #    Album                            Artist            Year    Tracks
  ───────────────────────────────────────────────────────────────────────
  1    GNX                              Kendrick Lamar    2024    12
  2    Mr. Morale & The Big Steppers    Kendrick Lamar    2022    19
  3    To Pimp A Butterfly              Kendrick Lamar    2015    16
```

---

### Album details + tracklist

```bash
./auxcord album "dark side of the moon"
```

```
  ╭────────────────────────────────────╮
  │  The Dark Side of the Moon (1973)  │
  │  Pink Floyd                        │
  │                                    │
  │  Type: album                       │
  │  Tracks: 10 tracks                 │
  │  Popularity: ███████░░░ 78         │
  ╰────────────────────────────────────╯

  📋 Tracklist

     1  Speak to Me            1:04
     2  Breathe (In the Air)   2:49
     3  On the Run             3:36
     4  Time                   7:02
     5  Money                  6:20
```

---

### Track details

```bash
./auxcord track "bohemian rhapsody"
```

```
  ╭──────────────────────────────────────────────╮
  │  Bohemian Rhapsody                           │
  │  Queen                                       │
  │                                              │
  │  Album: Bohemian Rhapsody (Soundtrack)       │
  │  Duration: 5:54                              │
  │  Track #: 7                                  │
  │  Popularity: ███████░░░ 75                   │
  ╰──────────────────────────────────────────────╯
```

---

### Similar artists

```bash
./auxcord related "arctic monkeys"
```

```
Artists similar to Arctic Monkeys (indie)

🔗 Related Artists

   1  Tame Impala             neo-psychedelic, indie
   2  The Neighbourhood
   3  Cigarettes After Sex    dream pop
   4  The Smiths              new wave, jangle pop
   5  Nirvana                 grunge, rock
```

---

## All Commands

| Command | Description |
|---------|-------------|
| `search <query>` | Search tracks, artists, and albums |
| `artist <name>` | Artist details + discography |
| `album <name>` | Album details + full tracklist |
| `track <name>` | Track details + preview link |
| `related <artist>` | Discover similar artists by genre |

---

## Tech Stack

- **[Go](https://go.dev/)** — Compiled, fast, single binary
- **[Cobra](https://github.com/spf13/cobra)** — CLI framework (used by kubectl, gh, Docker)
- **[Lip Gloss](https://github.com/charmbracelet/lipgloss)** — Terminal styling from Charm.sh
- **[zmb3/spotify](https://github.com/zmb3/spotify)** — Go Spotify API client
- **[Spotify Web API](https://developer.spotify.com/documentation/web-api)** — Music data

---

## Project Structure

```
auxcord/
├── main.go                     # Entry point
├── cmd/
│   ├── root.go                 # Root command + config init
│   ├── search.go               # Search tracks, artists, albums
│   ├── artist.go               # Artist details + albums
│   ├── album.go                # Album details + tracklist
│   ├── track.go                # Track details
│   └── related.go              # Similar artists by genre
├── internal/
│   ├── auth/
│   │   └── credentials.go      # Client credentials OAuth flow
│   └── ui/
│       ├── styles.go           # Lip Gloss style definitions
│       └── display.go          # All display functions
├── .env.example                # Credential template
└── .gitignore
```

---

## License

MIT

---

> Built by [TRINITY](https://github.com/TRINITY-21) — *"Pass the aux."*
