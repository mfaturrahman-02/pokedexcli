# Pokedex CLI

`pokedexcli` adalah proyek CLI berbasis Go untuk menjelajahi dunia Pokémon (rencana integrasi dengan [PokeAPI](https://pokeapi.co/)). Saat ini proyek berada di tahap awal: REPL interaktif, registry command, command dasar (`help`, `exit`), dan unit test untuk pembersihan input sudah berjalan.

## Fitur yang Sudah Berjalan

- REPL interaktif dengan prompt `Pokedex >` (membaca input dari `stdin` menggunakan `bufio.Scanner`).
- `cleanInput()` untuk mengubah input menjadi huruf kecil dan memecahnya berdasarkan whitespace.
- Registry command `getCommands()` bertipe `map[string]cliCommand`.
- Command bawaan:
  - `help` — menampilkan pesan bantuan dan daftar command yang tersedia.
  - `exit` — menampilkan pesan penutup lalu keluar dari program.
- Table-driven unit test `TestCleanInput` di `repl_test.go`.

## Cara Menjalankan

Prasyarat: Go sudah terpasang (proyek menggunakan Go 1.27.5).

```bash
go run .
```

Contoh sesi:

```text
Pokedex > help

Welcome to the Pokedex!
Usage:

help: Displays a help message
exit: Exit the Pokedex
Pokedex > exit
Closing the Pokedex... Goodbye!
```

## Cara Menjalankan Test

```bash
go test ./...
```

Gunakan flag `-v` jika ingin melihat detail setiap test:

```bash
go test -v ./...
```

## Struktur Proyek

| File | Deskripsi |
| --- | --- |
| `main.go` | Entry point program, memanggil `startRepl()`. |
| `repl.go` | Loop REPL, `cleanInput()`, struct `cliCommand`, dan registry `getCommands()`. |
| `repl_test.go` | Unit test table-driven untuk `cleanInput()`. |
| `command_help.go` | Implementasi callback command `help`. |
| `command_exit.go` | Implementasi callback command `exit`. |

## Roadmap / Next Steps

- [x] Setup struktur dasar proyek Go (`package main`)
- [x] Implementasi `cleanInput()` dan unit test table-driven
- [x] Loop REPL dengan `bufio.Scanner`
- [x] Registry command `getCommands()` dan struct `cliCommand`
- [x] Command `help` dan `exit`
- [x] Integrasi PokeAPI (HTTP client)
- [x] Command `map` dan `mapb` untuk menelusuri location areas
- [x] Command `explore` untuk melihat Pokémon di suatu area
- [x] Command `catch` untuk menangkap Pokémon
- [x] Command `inspect` untuk melihat detail Pokémon yang ditangkap
- [x] Command `pokedex` untuk menampilkan daftar Pokémon yang ditangkap
