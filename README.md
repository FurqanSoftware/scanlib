# Scanlib

Use Scanspec to validate input files and generate input parsing code in C99, C++14, Go, Java 8, JavaScript, and Python 3.

## Scanspec

Learn more about Scanspec [here](https://help.toph.co/drafts/scanspec).

### Examples

#### Two Integers

```
3 2
```

```
var A, B int
scan A, B
check A >= 0, A < 10, B >= 0, B < 20
eol
eof
```

``` c
#include <stdio.h>

int main() {
	int A, B;
	scanf("%d %d", &A, &B);

	return 0;
}
```

``` cpp
#include <iostream>

using namespace std;

int main() {
	int A, B;
	cin >> A >> B;

	return 0;
}
```

``` go
package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var A, B int
	fmt.Fscan(in, &A, &B)
}
```

``` py
A, B = map(int, input().split())
```

#### R, C, and Grid

```
3 5
**...
..*..
....*
```

```
var R, C int
scan R, C
check R >= 1, R < 25, C >= 1, C < 25
eol
var G [R]string
for i := 0 ... R
	scan G[i]
	check len(G[i]) == C
	check regexp.match(G[i], "^[*.]+$")
	eol
end
eof
```

``` cpp
#include <iostream>
#include <string>
#include <vector>

using namespace std;

int main() {
	int R, C;
	cin >> R >> C;
	vector<string> G(R);
	for (int i = 0; i < R; ++i) {
		cin >> G[i];
	}

	return 0;
}
```

``` go
package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var R, C int
	fmt.Fscan(in, &R, &C)
	G := make([]string, R)
	for i := 0; i < R; i++ {
		fmt.Fscan(in, &G[i])
	}
}
```

``` py
R, C = map(int, input().split())
G = [""] * R
for i in range(R):
	G[i] = input()
```

### Specification

#### Comments

A comment begins with the # character, and ends at the end of the line. A comment cannot begin within a string literal.

```
# This is a comment
```

#### Keywords

```
check else end eof eol for if scan scanln var
```

#### Types

```
bool
int
int64
float32
float64
string
[]T
```

A Scanspec is type-checked before any input is read. An undefined name, a mismatch of types, or a call with the wrong arguments is an error wherever it appears, including in a branch that the input never reaches.

#### Constants

```
true  false
```

`true` and `false` are predeclared constants of type `bool`.

An integer literal such as `10` or a float literal such as `2.5` has no type of its own. It takes the type of the operand it is used with, so `n < 10` compares in the type of `n`, and `n * 0.5` is a `float64` when `n` is an integer. A literal used on its own is an `int` if it fits in 32 bits and an `int64` otherwise, or a `float64` if it is a float literal.

#### Operators

```
+  -  *  /  **
==  !=  <  >  <=  >=
&&  ||
```

When the operands of an arithmetic or comparison operator have different numeric types, the narrower is converted to the wider, in the order `int`, `int64`, `float32`, `float64`. The order of the operands does not matter.

`==` and `!=` also compare two strings or two bools. The other comparison operators and the arithmetic operators work on numbers only.

Dividing an integer by zero is an error.

The `**` operator performs exponentiation. An integer raised to an integer is an integer, and the exponent must not be negative. If either operand is a float, the result is a `float64`.

`&&` and `||` evaluate their right operand only if the left one does not decide the result, so `i == 0 || A[i-1] <= A[i]` is safe when `i` is `0`.

#### Check Statements

```
check n > 0, n < 1000
check e > 0, f < 5.0
check n ** 2 < 1000000
```

#### Variable Declarations

```
var n int
var e, f float64
var a, b string
var G [R]string
var M [R][C]int
```

A variable declared in the block of a `for` or `if` statement, and the index of a for range statement, exist only until the end of that block. A block can declare a name that an enclosing block already declares, which hides the outer variable inside the block. Declaring a name twice in the same block is an error.

A variable starts at its zero value every time its declaration runs, so a variable declared in the body of a loop starts fresh on every iteration.

The length of an array is any integer expression that is not negative.

An array can have more than one dimension, with a length for each. An element is read, scanned and assigned with one index per dimension, as in `M[i][j]`. With fewer indices the result is an array of the remaining dimensions: `M[i]` is row `i`, an array of `C` integers that can be passed to any function that takes an array.

```
var M [R][C]int
for i := 0 ... R
	for j := 0 ... C
		scan M[i][j]
	end
	eol
	check arrays.sorted(M[i]), math.sum(M[i]) <= 1000
end
```

#### Scan Statements

```
scan n
scan a, e
scan e, f, n
scan G[2]
```

#### Scanln Statements

```
scanln S
scanln A, B
```

#### If Statements

```
if q == 1
	scan i, G[i]
else if q == 2
	scan a
else if q == 3
	scan l, h
else
	scan G[q]
end
```

#### Assignment Statements

```
s = s + A
G[i] = G[i] + 1
```

An integer can be assigned to a variable of either integer type or either float type, and a float to a variable of either float type. A float cannot be assigned to an integer variable.

#### For Range Statements

```
for i := 0 ... n
	scan G[i]
end
```

#### For Scan/Scanln Statements

```
var s string
var i int
for scan s, i
	# Scans s and i repeatedly until EOF
end
```

```
var s string
for scanln s
	# Scans line to s repeatedly until EOF
end
```

#### EOL Statements

The following indicates end of line.

```
eol
```
#### EOF Statements

The following indicates end of file.

```
eof
```

#### Built-in Functions

```
len(a): Returns the length of array or string a. For an array of more than one dimension, the length of the first.
toInt64(s, b=10): Parses string s in base b and returns in int64.
```

#### Modules

Built-in modules provide additional functions to make validation of input data easier.

##### arrays

Array validation functions.

```
arrays.sorted(A): Returns true if the array is sorted in non-decreasing order.
arrays.distinct(A): Returns true if all elements in the array are unique.
arrays.permutation(N, A): Returns true if A is a permutation of 1..N.
arrays.range(A, lo, hi): Returns true if all elements are in [lo, hi].
```

##### math

Mathematical functions.

```
math.abs(n): Returns the absolute value of n, in the type of n.
math.min(a, b): Returns the minimum of a and b, in the wider of their types.
math.max(a, b): Returns the maximum of a and b, in the wider of their types.
math.sqrt(n): Returns the square root of n.
math.log2(n): Returns the base-2 logarithm of n.
math.ceil(n): Returns the smallest integer not less than n.
math.floor(n): Returns the largest integer not greater than n.
math.pow(n, e): Returns n raised to the power of e, as the ** operator does.
math.sum(a...): Returns the sum of the arguments, which are integers and arrays of integers.
```

##### graphs

Graph check functions take node count N (1-indexed) and two parallel edge arrays U and V.

```
graphs.simple(N, U, V): Returns true if the graph has no self-loops or duplicate edges.
graphs.connected(N, U, V): Returns true if all N nodes are connected.
graphs.acyclic(N, U, V): Returns true if the graph has no cycles.
graphs.tree(N, U, V): Returns true if the edges form a tree on N nodes.
```

Example:

```
var N int
scan N
check N >= 1, N <= 100000
eol
var U [N-1]int
var V [N-1]int
for i := 0 ... N-1
	scan U[i], V[i]
	check U[i] >= 1, U[i] <= N
	check V[i] >= 1, V[i] <= N
	eol
end
check graphs.tree(N, U, V)
eof
```

##### numbers

Number theory functions for validating numeric properties.

```
numbers.prime(n): Returns true if n is a prime number.
numbers.gcd(a, b): Returns the greatest common divisor of a and b.
numbers.lcm(a, b): Returns the least common multiple of a and b.
numbers.coprime(a, b): Returns true if a and b are coprime.
```

##### strings

String validation functions.

```
strings.distinct(s): Returns true if all characters in s are unique.
strings.sorted(s): Returns true if s is sorted in non-decreasing order.
strings.palindrome(s): Returns true if s is a palindrome.
strings.lowercase(s): Returns true if s contains only lowercase letters.
strings.uppercase(s): Returns true if s contains only uppercase letters.
strings.alpha(s): Returns true if s contains only letters.
strings.digit(s): Returns true if s contains only digits.
strings.alphanumeric(s): Returns true if s contains only letters and digits.
strings.binary(s): Returns true if s contains only '0' and '1'.
strings.contains(s, sub): Returns true if s contains the substring sub.
```

##### regexp

Regular expression functions.

```
regexp.match(s, pattern): Returns true if s matches the pattern.
regexp.fullmatch(s, pattern): Returns true if the entire string s matches the pattern.
regexp.count(s, pattern): Returns the number of non-overlapping matches of pattern in s.
```

##### matrices

Matrix/grid validation functions.

```
matrices.dimensions(G, R, C): Returns true if string array G has R elements, each of length C.
```

## CLI

```
go install git.furqansoftware.net/toph/scanlib/cmd/scanlib@latest
```

Evaluate a Scanspec file against an input file:

```
scanlib eval scanspec input.txt
```

Or read input from stdin:

```
echo "3 2" | scanlib eval scanspec
```

Check Scanspec files for errors, such as undefined names and mismatched types, without evaluating them:

```
scanlib check scanspec
```

Each file with an error is listed with the error, and the exit status is non-zero if there are any.

Generate code that reads the input a Scanspec file describes, in `c99`, `cpp14`, `d8`, `go1`, `java8`, `nodejs10` or `py3`:

```
scanlib gen py3 scanspec
```

## Code Generation

The generators write starter code for a solution: a program that reads the input the Scanspec describes into variables, and leaves the rest to the solver. Checks are not part of the generated code, and a Scanspec has to pass `scanlib check` for code to be generated from it.

Not every language can read every Scanspec. `scanlib gen` fails with an error that says what is unsupported, and `gen.Generate` returns an error wrapping `gen.ErrUnsupported`.

| | C99 | C++14 | Go | Java 8 | JavaScript | Python 3 |
| --- | --- | --- | --- | --- | --- | --- |
| `int`, `int64`, `float32`, `float64` | Yes | Yes | Yes | Yes | Yes | Yes |
| `string` | No | Yes | Yes | Yes | Yes | Yes |
| Scanning a `bool` | No | No | Yes | Yes | Yes | Yes |
| Arrays of any number of dimensions | Yes | Yes | Yes | Yes | Yes | Yes |
| `scanln`, `for scanln` | No | Yes | Yes | Yes | Only if every read is of a whole line | Only if every read is of a whole line |
| `for scan` | Yes | Yes | Yes | Yes | Yes | Yes |
| `len`, `math.min`, `math.max`, `math.abs` | No | Yes | Yes | Yes | Yes | Yes |
| `toInt64` | No | No | No | Yes | Without a base | Yes |
| Other functions, outside checks | No | No | No | No | No | No |

Python code reads a line at a time, as in `A, B = map(int, input().split())`, where the reads of the Scanspec fall into whole lines. Otherwise it reads the whole input as a stream of tokens.

JavaScript code comes in two forms that differ only in how they get the input: `nodejs10` for Node.js, which reads it all with `fs.readFileSync`, and `d8` for the D8 shell, which reads it with `readline()`. Like Python code, it reads a line at a time where the reads of the Scanspec fall into whole lines, and a stream of tokens otherwise. An `int64` is a `BigInt`.

Java code is a class called `Solution` that reads with a `java.util.Scanner`. A variable that hides one of an enclosing block, which Java doesn't allow, is renamed with a number, as in `N2`.

A variable whose name is a reserved word in the target language is renamed with a trailing underscore.

## Library Usage

The evaluator supports timeout and cancellation via Go's `context.Context`:

``` go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
values, err := eval.Evaluate(source, input, eval.WithContext(ctx))
```

`Evaluate` returns the values of the variables declared at the top level of the Scanspec. An array is a slice, nested once per dimension: `var M [R][C]int` is returned as a `[][]int`.

To find the errors in a Scanspec without an input, such as when it is saved, use `check.Check`:

``` go
source, err := ast.ParseString("scanspec", src)
if err != nil {
	return err
}
err = check.Check(source)
```

To generate code from a Scanspec, call `gen.Generate` with one of `gen.Languages()`:

``` go
for _, language := range gen.Languages() {
	code, err := gen.Generate(language, source)
	if errors.Is(err, gen.ErrUnsupported) {
		// The language can't read this Scanspec.
		continue
	}
	// ...
}
```

## Editor Support

A CodeMirror 6 language package for Scanspec is available at [`contrib/codemirror/`](contrib/codemirror/). It provides syntax highlighting, code folding, and autocompletion for keywords, types, built-in functions, and module functions.

Build the Lezer grammar first:

```
cd contrib/codemirror
npm install
npm run build
```

Then use it in your editor:

``` javascript
import { scanspec } from "./scanspec.js"
import { EditorView, basicSetup } from "codemirror"

new EditorView({
  extensions: [basicSetup, scanspec()],
  parent: document.getElementById("editor"),
})
```
