Changelog
=========
( **English** / [Japanese](CHANGELOG_ja.md) )

v1.27.0
-------
Dec 15, 2026

- Changed cell text to be displayed in bold only when `-bold` is specified, as bold text may be difficult to read on some terminals. (#133, #134)
- Added `-no-color` option to disable colored output. (#135)

Thanks to @naoya2k

v1.26.0
-------
Nov 27, 2026

- Fix cursor positioning when pressing `End` or `Ctrl`-`E` in cell editing with a prediction displayed (update go-readline-ny to v1.16.2, #123)
- Fixed omission of separators before empty cells when using `-ofs`, while preserving text overflow into empty cells. (#125, #128)
- Ensure all rows are loaded before column cut/copy/paste operations to prevent inconsistent column counts. (#129)
- Add `I` (Shift-i) and `A` (Shift-a) keybindings to insert a column before or after the current column. (#126, #130)
- Add `Meta`+`=` keybinding to fit the all columns to their widest content (#124, #131, #132)

Thanks to @toolleeo

v1.25.0
-------
Oct 16, 2026

- Add `=` key to fit the current column to its widest content (#120, #121)

Thanks to @Dialga

v1.24.0
-------
Sep 24, 2026

- Add `s`/`S` keys to sort rows by the current column (#117, #118)
- Update go-readline-ny to v1.16.1

Thanks to @iwakawa

v1.23.3
-------
Aug 26, 2026

- Fix handling of single-line files without a trailing newline (#114-1,#115)
- Use OS newline as default for single-line files without a trailing newline (#114-2,#115)
- Add default newline when pasting a line without a trailing newline before the current line (#114-3,#115)

Thanks to @ikawaha

v1.23.2
-------
Apr 11, 2026

- Change Ctrl-L behavior during input (e.g. cell or filename editing) (#110):
  - Redraw the current input instead of clearing the entire screen.
  - Update go-readline-ny to v1.14.3 supporting redrawing the current input.

v1.23.1
-------
Mar 21, 2026

### Bug fixes

- Fix missing newlines when saving data entered entirely via terminal input; use OS default line endings when unspecified (#106)
- Fix incorrect delimiter when saving data entered entirely via terminal input; respect `-c` / `-t` options (#106)

### New features

- Allow canceling save and search operations with Ctrl-C (#105)
- Add `-lf` and `-crlf` options to control the default line ending for newly added lines (#107)

v1.23.0
-------
Mar 14, 2026

### Bug fixes

- Fixed an issue where the progress animation was cleared at the wrong position during long save operations. ([go-inline-animation#6], [go-inline-animation#7], #96)
- Preserve original file permissions when overwriting files (#97, #100)

### New features

- Changed file saving to use a temporary file until writing completes, eliminating any window where the original file could be left in a partial state. (#95)
- Indicate READONLY files explicitly when prompting for overwrite confirmation (#97)

### Documents

- Rename release note files to `CHANGELOG.md` and `CHANGELOG_ja`.md. (#94)

[go-inline-animation#6]: https://github.com/nyaosorg/go-inline-animation/pull/6
[go-inline-animation#7]: https://github.com/nyaosorg/go-inline-animation/pull/7

v1.22.0
-------
Feb 13, 2026

### User-Facing Changes

- Prevent creation of empty lines at EOF without newline characters. (#79)
- Fixed an issue where the version string was empty when installed via 'go install'. (#82, #84; Thanks to @gsmitheidw)
- Add `-version` option (#82, #85; Thanks to @gsmitheidw)

### API Changes & Deprecations

- Deprecate `KeyEventArgs.CursorRow` and `CursorCol`; use `CurrentRow()` and `CurrentCol()` instead. (#80)
- Export `Application.isDirty` as `IsDirty` (#81)

### Internal & Build Improvements

- Improved build portability by replacing local helper tools with `go run` (`make release`, `make manifest`, `make readme` and `make docs`). (#83, #87)

v1.21.2
-------
Feb 6, 2026

- Readline: `Meta`+`Ctrl`+`G` can now be used to cancel input (#74)

v1.21.1
-------
Jan 31, 2026

- Removed the line deletion assigned to the uppercase `D` key. This was done because the escape sequence for the left arrow key (`\x1B[D`) could be split in some environments, causing unintended behavior. Line deletion is still available via `dd`.(#65)
- Improved handling of the Escape key by treating it as a prefix key, preventing misinterpretation of split ESC sequences. (#66, #67)
- As a result, the key used to cancel cell editing has changed:
  - Previously: `Esc`
  - Now: `Ctrl-G` (consistent with Emacs behavior)
- The following internal libraries were updated as part of this change:
  - go-readline-ny: v1.12.3 → v1.14.1 (#68, #71)
    - Improved ESC prefix handling
  - go-ttyadapter: v0.2.0 → v0.3.0 (#70)
    - Switched to `tty8pe` for proper ESC sequence handling

v1.21.0
-------
Jan 24, 2026

- Print the value of `-delimiter` on the status line (#57)
- README: Normalize naming: use "Csvi" for the application name and `csvi` for the command (#58)
- Update startup message to use "Csvi" instead of "csvi" (#58)
- Internal: slightly improved handling of halfwidth voiced sound marks during truncation. (#59)
  - Work around width miscalculation by inserting U+007F before them
- Internal: "internal/nonblock": `(*NonBlock) TryFetch` now returns `os.ErrDeadlineExceeded` instead of `io.EOF` when a timeout occurs. (#61)
- Display a text animation while waiting for a save operation to complete. (#62)

v1.20.1
-------
Jan 18, 2026

- Merge bug fixes from v1.19.x series
  - Fix CPU spinning when saving while CSV data is still being loaded (#54,v1.19.4)
  - Fix CPU spinning when the CSV has fewer rows than the screen height (#52,v1.19.3)
  - Fix CPU spinning after CSV loading completed (#49, #50,v1.19.2)

v1.20.0
-------
Jan 17, 2026

- Pressing `Shift`+`R` now edits the current cell using the editor specified by the `-exteditor` option. If not specified, it behaves the same as `r` and uses the built-in readline. (#43)
- Add `-o` option that specifies the filename to write when reading csv from standard input (#45)
- Change the save prompt default filename from `-` to empty and require explicit input for standard input (#46)
- Add `-delimiter` option that specifies the field separator (#47)
- Fix display overflow caused by halfwidth kana with voiced/semi-voiced sound marks (#48)

v1.19.4
-------
Jan 18, 2026

- Fix CPU spinning when saving while CSV data is still being loaded (#54)

v1.19.3
-------
Jan 18, 2026

- Fix CPU spinning when the CSV has fewer rows than the screen height (#52)

v1.19.2
-------
Jan 16, 2026

- Handle a case where CPU spins after data loading is finished (#49,#50, Thanks to @presianbg)

v1.19.1
-------
Jan 4, 2026

- Fix panic when used as a library and `Config.CellWidth` is nil (#41)

v1.19.0
-------
Dec 25, 2025

- Print the separator specified by `-ofs` in gray. (#33)
- Previously, the tool was not operable until at least 100 lines were read or EOF was reached. Now it becomes operable as soon as a single line is read. (#34)

v1.18.0
-------
Dec 14, 2025

- Prevent key input responsiveness from being blocked even when CSV data reading stalls. (#28)
  ( e.g.: `pwsh -Command "Get-Content utf_ken_all.csv ; Start-Sleep 15" | csvi` )
- Previously, the save operation waited to finish reading all remaining data before prompting for the file name. Now the file-name prompt is shown first, and the full data read runs in the background. (#28)
- When saving, the default file name was previously taken from the file originally loaded, but it is now taken from the most recently loaded or saved file. (#31)
- Preserved original file permissions when overwriting. (#31)
- Skipped creating backups when writing to non-regular files. (#31)
- Fix a bug where error checks were missing when removing or renaming existing backup files. (#31)

v1.17.1
-------
Dec 9, 2025

- Fixed an issue where `u` (undo) restored the value from the initial load instead of the last save.

v1.17.0
-------
Dec 7, 2025

### Specification Changes

- Truncate text that exceeds the cell width and append U+2026 (ellipsis). (#15 and #19 thanks to @toolleeo)
- Implement `-ofs STRING` to specify the separator between cells. (#15 and #19, thanks to @toolleeo)
- Map x to clear the current cell (#16, #21, thanks to @toolleeo)
  ( The previous behavior—deleting the cell and shifting the cells on the right—is still available via `dl`, `d`+`SPACE`, `d`+`TAB`, and `dv`. )
- Track whether the file has been modified (#23)
  - Display `*` in the status line when there are unsaved changes
  - When executing the `q` command, prompt whether to save the changes (#17, thanks to @toolleeo)
- Implement page up/down (#22, #24, thanks to @wumfi)
- Assign `gg` as an additional keybinding for moving to the first row. (#18, #25, thanks to @toolleeo)

### Internal Changes

- Replace all PowerShell-based test scripts with Go test files so that the test suite can run on GitHub Actions and other non-Windows environments. (#14)

v1.16.0
-------
Nov 24, 2025

### Bug Fixes

- Fix: Kill buffer of readline was cleared between sessions (#11)

### Specification Changes

- Add key bindings: (#7, #8 and #12, Thanks to @toolleeo)
    - `dl`, `d`+`SPACE`, `d`+`TAB`, `dv`, `x` (delete the current cell)
    - `dd`, `dr`, `D` (delete the current line)
    - `dc`, `d|` (delete the current column)
    - `yl`, `y`+`SPACE`, `y`+`TAB`, `yv` (copy the values of the current cell to kill-buffer)
    - `yy`, `yr`, `Y` (copy the values of the current row to kill-buffer)
    - `yc`, `y|` (copy the values of the current column to kill-buffer)
    - `p` (paste the values of kill-buffer after the current cell, row or column)
    - `P` (paste the values of kill-buffer before the current cell, row or column)
    - `ALT`-`p`, `ESC`+`p` (overwrite the current cell/row/column with the content of the kill-buffer)
- Assigned `ESC`+`q` as quitting because `ESC` had been assigned for quitting before, but is now used as a prefix key for 2-stroke commands (`q` still works as before). (#12)

### Internal Changes

- Internal maintenance: updated dependencies and removed staticcheck warnings. (#6)

v1.15.1
-------
Oct 19, 2025

### Specification Changes

- **Removed runtime measurement for ambiguous-width Unicode characters**
  Previously, `csvi` determined the display width of ambiguous-width characters (e.g., `∇`) by printing them and reading the cursor position using `ESC[6n]`.
  This caused issues on some older terminals and added unnecessary complexity, so the feature has been removed.
  The program now relies solely on [mattn/go-runewidth] for width determination.
  In most cases it works correctly, but if the width is misdetected, you can control it with the environment variable `RUNEWIDTH_EASTASIAN`:

  - Double-width: `set RUNEWIDTH_EASTASIAN=1`
  - Single-width: `set RUNEWIDTH_EASTASIAN=0` (any non-`1` value with at least one character is also valid)

  The options `-aw`, `-an`, and `-debug-bell` have been removed accordingly.

  [mattn/go-runewidth]: https://github.com/mattn/go-runewidth

- **Added automatic light-background detection**
  When the environment variable `COLORFGBG` is defined as `(FG);(BG)` and the foreground value `(FG)` is smaller than `(BG)`,
  `csvi` now automatically uses color settings for light backgrounds (equivalent to `-rv`).

### Bug Fixes

- Fixed an issue where executing

  ```
  echo "ihihi" | csvi -auto "w|-|q|y" > file
  ```

  resulted in unwanted text

  ```
  \r   Calibrating terminal... (press any key to skip)\r
  ```

  appearing at the beginning of the output file.
  This was caused by fallback handling in the old width-measurement logic, which has now been removed, so the problem no longer occurs.

### Internal Changes

- Moved command-line option parsing from the main package `cmd/csvi` to the subpackage `startup`.
- Removed the deprecated function `(Config) Main`.

v1.15.0
-------
Oct 10, 2025

- Added key bindings `]` and `[` to adjust the width of the current column (widen and narrow, respectively).
- Added `-rv` option to prevent unnatural colors on terminals with a white background
- At startup, the width of ambiguous-width Unicode characters was being measured, but on terminals that do not support the cursor position query sequence `ESC[6n`, this could cause a hang followed by an error. To address this:
    - `-aw` (treat ambiguous-width characters as 2 cells) and `-an` (treat ambiguous-width characters as 1 cell) options were added to skip the measurement and explicitly specify the character width.
    - If `ESC[6n` is not supported, the program now continues without aborting.
- Suppress color output if the `NO_COLOR` environment variable is set (following https://no-color.org/ )
- Added support for FreeBSD/amd64
- Added API functions `(Config) EditFromStringSlice`, `uncsv.NewRowFromStringSlice` and and `(*_Application) MessageAndGetKey`.
- Split the `"csvi"` package into subpackages such as `"internal/ansi"`, `"internal/manualctl"`, `"legacy"`, and `"candidate"`.

v1.14.0
-------
Jun 2, 2025

- Added `L` (Shift-L) command to reload the file using a specified encoding to correct detection errors
   - Encoding name completion is supported.
   - UTF-16LE and UTF-16BE are not supported yet.
- Added search command (`*` and `#`) to find the next occurrence of the current cell's content

v1.13.1
-------
Jun 25, 2025

- Made it possible to build with Go 1.20.14 to support Windows 7, 8, and Server 2008 or later.

v1.13.0
-------
May 14, 2025

### Experimental Release for macOS Users

This release includes a **macOS build for the first time**!

We don't have access to a macOS environment, so we can't test it ourselves.
If you're a macOS user and willing to help, **please try it and report back** through GitHub Issues or Discussions.

Thank you for your support!

### Other changes

- Added `-title` option to display a title row above the header row.

v1.12.0
-------
Oct 8, 2024

- [#4] Define the different width for cells. e.g., `-w 14,0:10,1:20` means: the first-column has 10 characters wide, the second 20, and other 14. (Thanks to [@kevin-gwyrdh])
- Fix: panic when 0 bytes files (`nul` or `/dev/null`) were given

[#4]: https://github.com/hymkor/csvi/issues/4
[@kevin-gwyrdh]: https://github.com/kevin-gwyrdh

v1.11.1
-------
Oct 7, 2024

- Fix: suggestions did not start when the original value of the current cell was empty
- Fix: the search target for suggestions shifted one column to the right when inserting a cell value with `a`.

v1.11.0
-------
Oct 6, 2024

- While entering text in a cell, automatically display suggestions from cells in the same column that contain the current input. Press → or Ctrl-F to accept. [go-readline-ny v1.5.0]
- Support the hankaku-kana mode on the SKK input (`Ctrl-Q` to enter the hankaku-kana mode from SKK kana mode) [go-readline-skk v0.4.0]

[go-readline-ny v1.5.0]: https://github.com/nyaosorg/go-readline-ny/releases/tag/v1.5.0
[go-readline-skk v0.4.0]: https://github.com/nyaosorg/go-readline-skk/releases/tag/v0.4.0

v1.10.1
-------
Jun 10, 2024

- Modifying package
    - When the cell validation fails, prompt to modify the input text

v1.10.0
-------
Jun 02, 2024

- When `-fixcol` is specified
    - Fix: `o` and `O`: inserted column was always the first one of the new line
    - Fix: `O`: the line of cursor is incorrect before new cell text is input
- Add a new option to protect header (`-p` and `Config.ProtectHeader`)
- Do not create a row contains nothing but EOF.
- Modifying package
    - Added a mechanism for cell input validation
    - Change the parameter type of hander function for key pressed from Application to KeyEventArgs (Compatiblity broken)
    - Unexport type `Application` and `(*Config) Edit` returns `*Result` instead

v1.9.5
------
May 27, 2024

- Modifying package
    - User functions can be assigned to keys
    - `csvi.Result` is the alias of `csvi.Application` now

v1.9.4
------
May 26, 2024

- Fix: panic occured when no input lines were given. It is a bug existing only on v1.9.3 whose executable was not released
- Modifing package
    - Make `uncsv.Cell.Original()` that returns the original value before modified.
    - When `Config.FixColumn` is set true, the new row which `o` & `O` insert has all columns same as the row cursor exists
    - `csvi.Result` has removed rows in a field.

v1.9.3
------
May.17, 2024

- Modifing pacakge
    - Change the return value of `Config.Edit` from `(*RowPtr,error)` to `(*Result,error)`

v1.9.2
------
May.12, 2024

- Modifing package
    - Use 14 for the default of csvi.Config.CellWidth
    - Implement csvi.Config.Edit as a function instead of csvi.Config.Main

v1.9.1
------
May.09, 2024

- Fix timing to close the terminal input was incorrect
  (For some reason it hasn't surfaced as a problem)

v1.9.0
------
May.08, 2024

- Add the option `-fixcol` that disables keys `i`,`a`, and `x` not to shift columns.
- Move the main function to the sub-package `cmd/csvi` to be available as a package of Go
- Add the option `-readonly` that forbide changing the value of cell. When enabled, "q" shutdowns csvi immediately

v1.8.1
------
Apr.26, 2024

- Fix: crashed on starting `csvi` with no arguments
- Fix: a cell were not flipped when the cursor was in a cell with no text.
- Fix: the foreground color was not black, but gray.
- Change the case STDOUT or STDERR is used on no arguments to make the content of foo.txt becomes `foo\r\n` when executing `echo "foo" | csvi -auto "w|-|q|y" > foo.txt`

v1.8.0
------
Apr.24, 2024

- Update the read bytes of the status line 4 times per second.
- Reduced the number of times ERASELINE(ESC[K) is output for too slow terminal to improve the speed to update screen.

v1.7.1
------
Apr 16 2024

- Set cursor on or off when yes or no is asked.
- Fix the problem (since v.1.6.0) that the cursor position could become invalid after moving from a long line to a short line, causing a crash when editing.

v1.7.0
------
Apr 15 2024

- Added the `-auto` option to enable running automated tests even without Expect-Lua. Using this option, all test programs were rewritten in PowerShell. nkf32 is no longer required for testing.
- Added the `-16le` and `-16be` options to force interpretation as UTF-16 little-endian or big-endian encoding, respectively.
- `-semicolon`: Enabled using semicolons as field delimiters (for some European locales that use commas as decimal separators). Considered allowing arbitrary delimiter strings, but decided against it to avoid potential issues.
- `-nonutf8`: Added an option to handle cases where data is incorrectly interpreted as UTF-8 when it is not actually encoded that way.
- Added the `-help` option to display a list of available options.
- Increased the number of leading bytes checked to detect UTF-16 encoding from the previous value to 10 bytes.

v1.6.0
------
Apr 8 2024

- Rename from CSView to CSVI because not a few products that have the same name exist in the same category.
- Previously, users must have waited until all the lines were read, but now users can operate when the first 100 lines are read. The rest lines are read while waiting for key input.
- Improve memory efficiency by holding row data with "container/list" now, those were held with slice.
- Fix: `o` after `>`: the last line was joined with the previous line in the saved file.
- Prevent the displayed position from being incorrect even when it contains the character whose width is difficult to judge
- Fix: the problem abortion at starting on Windows 8.1
- Enable to build without `env GOEXPERIMENT=rangefunc`
- Show (CURRENT-COLUMN-POSITION,CURRENT-ROW-POSITION/ALL-READ-ROWS-NUMBER) on the status line.

v1.5.0
------
Mar 31 2024

- Support UTF16
    - Judge the file encoding UTF16 when the first two bytes are `\xFE\xFF` or `\xFF\xFE`, or `\0` is one of the two bytes

v1.4.0
------
Mar 27 2024

- Fix the problem the cache buffer for drawing did not work on v1.3.0
- Set 1 as the default value of `-h` option and the first line is fixed header on default
    - To disable, use `-h 0`
    - Change the type `uint` (unsigned integer)
- The width of the cells can be changed with `-w uint`
- Even when the double quotations get redundant as the result to edit, they are not removed now
- When inputting the save filename, the initial position of the cursor is now before the extension
- Modifying the package `uncsv`
    - Rename: `(Cell) ReadableSource` → `(Cell) SourceText()`
    - Implment: `(Cell) Source` that returns the binary value before decoding

v1.3.0
------
Mar 25 2024

- `[CRLF]` or `[LF]` in the status line now indicates the line feed code of the current line instead of the representative line feed code of the entire file.
- Rename sub-package: `csv`(`unbreakable-csv`) to `uncsv`(`uncsv`)
- The first few lines can now be fixed as header lines.(`-h int`)

v1.2.0
------
Feb 29 2024

- `a`,`o`,`O`: make new cell and repaint before getline is called
- Readline: Ctrl-P: fetch the value of the cell above the same column
- Readline: TAB: complete with the values of the cell above the same column
- In principle, data other than cells changed by the user will remain as they are
    - If ByteOrderMark is attached to the beginning of the file, do not delete
    - Do not insert ByteOrderMark if there is no BOM at the beginning of the file
    - For cells that do not contain line breaks or commas, double quotation marks are not added or deleted , and the current status is kept
    - Even if the line break code is different from LF or CRLF for each line, maintain it as much as possible.
- `a`: works same as `r` when the current line is empty
- `w`: support filename completion
- Enabled to specify encoding other than UTF8 with `-iana NAME` (mainly for Linux)
- Cell source data is now displayed on the status line.
- Draw underline on the modified cells
- Implement `"`: enclose or remove double quotations if possible
- Implement `u`: restore the original value of the current cell
- Fix: cell width was incorrect when it contained characters whose widths are ambiguous
- Add key assigns: `G`:Go to EOF, `Enter`:go to next line, `TAB`:go to the rightside cell, `Shift`+`TAB`:go to the leftside cell

v1.1.3
------
Feb 16 2024

- Fix: the attributes of text converted by SKK were incorrect on Windows 8.1

v1.1.2
------
Oct 01 2023

- Strings being converted with SKK are now displayed as reversed or underlined
- Fix: SKK failed to start when user-jisyo file did not exist

v1.1.1
------
Sep 20 2023

- Use `:` for the path list separator instead of `;` from %GOREADLINESKK% on Linux

v1.1.0
------
Sep 20 2023

- Backport from [lispread]
    - Implement 'y'(yank) and 'p'(paste)
    - "o" and "O" query the text for the new cell now
    - Fix: error was not reported when the specified file is a directory
    - When no arguments are given and stdin is terminal, start with 1 cell immidiately
    - Support [go-readline-skk]

[lispread]: https://github.com/hymkor/lispread
[go-readline-skk]: https://github.com/nyaosorg/go-readline-skk

v1.0.0
------
Sep 11 2023

- Fix for the the imcompatibility between v0.8.3 and v0.14.0 of go-readline-ny

v0.6.2
------
Nov 23 2022

- Fix: (#3) Too long field breaks the screen layout

v0.6.1
------
Feb 19 2022

- Display [TSV],[CSV],[LF],[CRLF] on the status line.

v0.6.0
------
Dec 10 2021

- Change visual:
    - Change the field width 12 to 14
    - Change the background pattern: blue-ichimatsu -> gray-stripe
    - Show all cell string when the rightside cell is empty
    - Show `[BOM]``[ANSI]` marks
- `w` can override exist file
    - Output with ansi-encoding if input file is encoded by ansi-encoding
    - Fix: on Linux, the size of the output was zero bytes
    - BOM is restored to the saved file when original file has a BOM
- Fix: empty lines in the input data were ignored.
- `x`: assign delete cell same as `d`

v0.5.0
------
Mar 27 2020

- `o` - append a new line after the current line
- `O` - insert a new line before the current line
- `D` - delete the current line

v0.4.0
------
Nov 4 2019

- Support window resized
- Implement Ctrl-L repaint
- `w`: (save)
    - field separator for output becomes one for input now
    - do not overwrite to a existing file
    - default fname is args[0] or "-"
    - filename '-' means stdout
- Use stderr for drawing rather than stdout
- `q`: (quit) ask yes/no

v0.3.0
------
Nov 2 2019

- Support editing and writing to the file.

v0.2.0
------
Oct 31 2019

- Implement search command `/`,`?`,`n`,`N`

v0.1.0
------
Oct 27 2019

- first release
