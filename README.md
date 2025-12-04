**Ascii Art CLI**

- **Purpose:** A small CLI that renders text as ASCII art using selectable font styles (`standard`, `shadow`, `thinkertoy`).

**Build & Run**
- **Build:**

```bash
go build -o ascii-art ./cmd
```
- **Run from source:**

```bash
go run ./cmd -standard "Hello"
```

**Flags & Arguments**
- **-shadow / -thinkertoy / -standard:** Choose the ASCII font style. If none is provided, `standard` is used.
- **Argument:** The program expects exactly one argument (the text to transform). Example: `"Hello"`.
- **Newlines:** The current implementation treats the literal sequence `\\n` inside the argument as a line break. Example: `"Line1\\nLine2"`.

**Font files**
- Font files are read from the `data/` directory (paths used by the program):
  - `data/standard.txt`
  - `data/shadow.txt`
  - `data/thinkertoy.txt`
- To add or update fonts, place the `.txt` files in `data/` with the same block format (8 lines per character + separator line).

**Tests**
- Run unit tests with:

```bash
go test ./...
```

**Performance & Caching (notes)**
- Currently the program reads font files from `data/` on each run. For faster cold-starts in environments that fetch fonts remotely, implement a lazy disk cache (download once and save under the user cache directory) or embed fonts at build time using `//go:embed`.
- Use `strings.Builder` and a pre-parsed `map[rune][]string` (already used in the codebase) for efficient transforms.


**License**

Licensed under the MIT License. See the [`LICENSE`](LICENSE) file for details.
