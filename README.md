# Go CLI Calculator

A simple command-line calculator built with **Go**. This project is part of my journey learning Go, exploring its syntax, standard library, error handling, slices, functions, and command-line argument handling.

The calculator supports basic arithmetic operations and provides two evaluation modes: standard operator precedence (BODMAS) and left-to-right evaluation.

## Features

- Addition (`+`)
- Subtraction (`-`)
- Multiplication (`*`)
- Division (`/`)
- BODMAS evaluation mode by default.
- Optional left-to-right evaluation using the `--ltr` flag.
- Floating-point calculation results.
- Division-by-zero protection.
- Coloured terminal output using [fatih/color](https://github.com/fatih/color).

## Requirements

- [Go](https://go.dev/dl/) installed on your machine.
- Git (optional).

## Installation

Clone the repository:

```bash
git clone <repository-url>
```

Navigate into the project directory:

```bash
cd calculator
```

Install the dependencies:

```bash
go mod tidy
```

## Usage

### Run the calculator

```bash
go run . "3+5"
```

By default, the calculator evaluates expressions using BODMAS operator precedence.

### Left-to-right evaluation

Use the `--ltr` flag to evaluate expressions from left to right, regardless of operator precedence.

```bash
go run . --ltr "3+5*2"
```

### Examples

**BODMAS mode:**

```bash
go run . "3+5*2"
```

Expected result:

```text
Result: 13
```

**Left-to-right mode:**

```bash
go run . --ltr "3+5*2"
```

Expected result:

```text
Result: 16
```

**Division:**

```bash
go run . "10/2"
```

Expected result:

```text
Result: 5
```

## Building an Executable

You can build the calculator into an executable instead of running it through `go run`.

```bash
go build
```

On Windows, this produces `calculator.exe`.

Run it with:

```bash
./calculator.exe "10+5*2"
```

For left-to-right evaluation:

```bash
./calculator.exe --ltr "10+5*2"
```

## Project Structure

```text
calculator/
├── go.mod
├── go.sum
├── main.go
└── README.md
```

## What I Learned

While building this project, I explored several Go concepts:

- **Command-line arguments:** Using `os.Args` to receive expressions and flags.
- **Slices:** Creating, appending, searching, and removing elements from slices.
- **Strings and runes:** Working with characters and converting between strings and runes.
- **Type conversion:** Converting strings to floating-point numbers with `strconv.ParseFloat`.
- **String formatting:** Converting calculation results back to strings with `strconv.FormatFloat`.
- **Error handling:** Returning and handling errors from functions.
- **Recursion:** Repeatedly evaluating an expression until a final result is obtained.
- **Functions:** Separating arithmetic operations and expression processing into reusable functions.
- **Packages:** Using Go's standard library and an external package for terminal colours.

## Current Limitations

This is an early version of the calculator. Some features and edge cases are not supported yet:

- Decimal numbers are not currently supported as input.
- Negative numbers and unary operators are not supported.
- Expressions containing spaces are not supported.
- Invalid characters are not yet properly rejected.
- Division by zero currently triggers a panic.
- Operator precedence still needs refinement to ensure multiplication and division are evaluated left to right when they have equal precedence.

## Future Improvements