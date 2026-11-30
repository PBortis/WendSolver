# Puzzle File Format (`.wend`)

Each `.wend` file holds one or more Wend puzzles. **Every line is one complete
puzzle**, so a file can be read and processed one line at a time.

## The puzzle

A Wend puzzle is a grid of letters with some wall cells. The goal is to split
all open cells into hidden words with these rules:

- A word is traced through letters that touch **up, down, left or right**
  (not diagonally).
- Walls cannot be used.
- Every open cell belongs to **exactly one** word.
- The puzzle gives the **length** of each word, but not the words themselves.

## Line format

A line has five fields separated by single spaces:

```
<id> <rows> <cols> <lengths> <grid>
```

| Field     | Type                   | Meaning                                                      |
|-----------|------------------------|--------------------------------------------------------------|
| `id`      | positive integer       | Unique puzzle ID. Output is reported in ID order.            |
| `rows`    | positive integer       | Number of rows in the grid.                                  |
| `cols`    | positive integer       | Number of columns in the grid.                               |
| `lengths` | comma-separated ints   | Length of each hidden word, e.g. `4,5,7,8,9`.                |
| `grid`    | `/`-separated rows     | Each row is `cols` characters: a letter `A`–`Z` for an open cell or `#` for a wall. |

Blank lines are ignored.

## Example: `sample.wend`

```
1 7 7 4,5,7,8,9 ##SAT##/#AFNFI#/TN#D#WS/AHSIETA/SY#L#CT/#ESBPE#/##TAS##
```

| Field     | Value                                         |
|-----------|-----------------------------------------------|
| `id`      | `1`                                           |
| `rows`    | `7`                                           |
| `cols`    | `7`                                           |
| `lengths` | 5 words, of lengths 4, 5, 7, 8 and 9          |
| `grid`    | 7 rows, shown below                           |

Splitting the grid at each `/` gives the board, with rows numbered from 0 at
the top and columns from 0 at the left:

```
        col: 0 1 2 3 4 5 6
      row 0: # # S A T # #
      row 1: # A F N F I #
      row 2: T N # D # W S
      row 3: A H S I E T A
      row 4: S Y # L # C T
      row 5: # E S B P E #
      row 6: # # T A S # #
```

The board has 33 open cells and 4 + 5 + 7 + 8 + 9 = 33, so the word lengths
cover the board exactly.

## Validity rules

A line is rejected with an error if any of the following are true:

1. It does not have exactly five fields.
2. `rows`, `cols` or any value in `lengths` is not a positive integer.
3. `grid` does not have exactly `rows` rows, or any row does not have exactly
   `cols` characters.
4. `grid` contains a character other than `A`–`Z` or `#`.
5. The word lengths do not add up to the number of open (non-`#`) cells.
6. Two lines in the same file use the same `id`.

## Why one puzzle per line

- **Streaming:** the reader passes each puzzle on as soon as its line is read,
  so later stages can start working before the whole file is loaded, and
  memory use does not grow with file size.
- **Independent records:** no line depends on another, so any line can be
  parsed and solved on its own.
- **Easy dataset building:** files can be combined, shuffled or split with
  standard tools, for example:

  ```sh
  cat easy.wend hard.wend | shuf > mixed.wend
  ```

## Writing your own puzzle

1. Draw the board, using `#` for walls.
2. Join the rows with `/`.
3. Count the open cells and choose word lengths that add up to that count.
4. Write the line as `id rows cols lengths grid`, giving each puzzle a new `id`.
