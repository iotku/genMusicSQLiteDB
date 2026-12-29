# genMusicSQLiteDB
Generate a SQLite Database of Music files (and accociated metadata) from a folder

genMusicSQLiteDB requires go 1.16 or later as it implements [filepath.WalkDir](https://pkg.go.dev/path/filepath#WalkDir).

Tags are read via the "tag" library: https://github.com/dhowden/tag

sqlite3 driver: https://github.com/mattn/go-sqlite3 (requires gcc)

## Usage

### Create media.db for mumzic
`$ genMusicSQLiteDB [path/to/music/directory]`

This creates a media.db (Currently hardcoded filename) containing 4 colums ("artist", "album", "title", "path")

### Relative paths

Use `genMusicSQLiteDB -relative /path/to/music` to store `Artist/track.flac` instead of `/path/to/music/Artist/track.flac`. Use the same option for subsequent scans. This mode is for a single library root and cannot be combined with `-prefix` or `-trim`.

The default is unchanged. Only use relative paths with a reader that resolves them against the library root. Switching modes on an existing database causes the scanner to re-index its entries.

### Supported Formats
Currently genMusicSQLiteDB program looks for .flac/.mp3/.opus files.
