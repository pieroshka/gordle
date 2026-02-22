<h1 align="center">gordle</h1>

<span align="center">
<figcaption>
<i>"No way this is a word"</i> - me, probably
</figcaption>
</span>

## Overview

My first attempt at making a TUI game and getting to know [bubbletea](https://github.com/charmbracelet/bubbletea)
The game is a self-contained binary, embeds all words at compile time and doesn't require internet connection.
Every launch uses a new random word from [this list](words/resources/valid_solutions.txt)

## Download

To download and install the game locally on your machine, [you should have Go >= 1.24 installed](https://go.dev/doc/install).
Once you have it, run:

```bash
go install github.com/pieroshka/gordle
```

### or alternatively

Grab a prebuilt binary from [the releases tab](https://github.com/pieroshka/gordle/releases) and put it on your PATH

## Run

Once installed, you should be able to launch the game from your shell

```bash
gordle
```

## Showcase

<table>
    <tr>
        <td><img src=.github/static/victory.png /> </td>
        <td><img src=.github/static/already_submitted.png /> </td>
        <td><img src=.github/static/input_too_short.png /> </td>
    </tr>
    <tr>
        <td><img src=.github/static/invalid_input.png /> </td>
        <td><img src=.github/static/loss.png /> </td>
    </tr>
</table>
