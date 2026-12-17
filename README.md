# twich

`twich` is a command-line tool that displays live chat from Twitch and YouTube
in one terminal. It is written in Go and uses a small Python proxy to read
YouTube Live chat.

## Requirements

- Go 1.25.5 or later to build from source.
- Python 3 and `pip` for YouTube chat. Twitch-only use does not require Python.
- Network access to Twitch IRC and/or YouTube, depending on the chat sources.

## Installation

Clone the repository and install the Python dependencies if you plan to use
YouTube chat:

```sh
git clone https://github.com/mdxabu/twich.git
cd twich
python3 -m pip install -r requirements.txt
go build -o twich .
```

The Python dependencies can be installed in a virtual environment instead:

```sh
python3 -m venv .venv
source .venv/bin/activate
python -m pip install -r requirements.txt
```

The executable looks for `python3` on `PATH` when YouTube chat is requested.
For Twitch-only use, build the binary with Go and skip Python setup.

## Usage

Pass either or both chat sources. Twitch expects a channel username. YouTube
accepts a channel handle, channel URL, or live video ID; for a channel, it
connects to the currently active live stream.

```sh
# Twitch and YouTube together
./twich chat --twitch helpytv --youtube @mkbhd

# Twitch only
./twich chat -t helpytv

# YouTube by channel URL
./twich chat -y https://www.youtube.com/@mkbhd

# YouTube by live video ID
./twich chat -y JFfPyuo67E8
```

Use `./twich --help` for the top-level help or `./twich chat --help` for
command-specific examples and flag descriptions.

## Docker

Build the image from the repository root:

```sh
docker build -t twich .
```

Run both chats, or pass only the source you need:

```sh
docker run --rm -it twich chat --twitch s0mcs --youtube @mkbhd
docker run --rm -it twich chat --youtube JFfPyuo67E8
```

The image includes Go-built `twich`, Python 3, and the Python dependencies. It
does not require a local Go or Python installation. The default container
command displays CLI help:

```sh
docker run --rm twich
```

## Troubleshooting

- **YouTube chat does not start:** Confirm `python3` is on `PATH` and install
  the dependencies with `python3 -m pip install -r requirements.txt`. You can
  check them with `python3 -c "import httpx, pytchat"`.
- **No YouTube stream is found:** Channel-based lookup requires the channel to
  be live. Check the handle or URL, or pass the live video ID directly.
- **No chat appears:** Confirm the channel or stream is active and that your
  network allows outbound connections to Twitch and/or YouTube.
- **Docker cannot connect:** Check that Docker has network access; the
  container needs outbound connectivity to each selected chat service.
- **Usage error:** At least one of `--twitch` or `--youtube` must be supplied.
  Run `./twich chat --help` (or `docker run --rm twich chat --help`) to see
  accepted values and examples.
