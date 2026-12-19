"""Intermediate courses: 11 lessons in each of the four languages. Shared concepts,
quizzes and challenge links live here once; only the notes and the example code are
per language. Every example's output is verified in the sandbox by TestLessonExamples."""

LANGS = ["go", "python", "javascript", "typescript"]
NAMES = {"go": "Go", "python": "Python", "javascript": "JavaScript", "typescript": "TypeScript"}
SUMMARY = {
    "go": "Strings, sorting, sets, number puzzles, recursion and dynamic programming in Go.",
    "python": "Strings, sorting, sets, number puzzles, recursion and dynamic programming in Python.",
    "javascript": "Strings, sorting, sets, number puzzles, recursion and dynamic programming in JavaScript.",
    "typescript": "Strings, sorting, sets, number puzzles, recursion and dynamic programming, fully typed.",
}


def build(L, q, go):
    def ex(g, p, j, t=None):
        return {"go": g, "python": p, "javascript": j, "typescript": t if t is not None else j}

    def lesson(slug, module, title, text, notes, examples, output, quiz, challenge, more=()):
        return dict(slug=slug, module=module, title=title, text=text, notes=notes, examples=examples,
                    output=output, quiz=quiz, challenge=challenge, more=list(more))

    LESSONS = [
        lesson("text-processing", "Strings and text", "Splitting, joining and sorting text",
               "Text is a sequence of characters. Splitting breaks a line into words, and joining glues pieces back together with a separator between them.\n\n"
               "Sorting the letters of a word gives it a fingerprint: two words are anagrams exactly when their sorted letters are equal.",
               {"go": "In Go, `strings.Fields` splits on any whitespace and `strings.Join` glues the pieces back. Strings cannot be changed, so convert a word to a byte slice with `[]byte(word)` before sorting its letters with `sort.Slice`.",
                "python": "In Python, `split()` with no argument splits on whitespace and `'-'.join(parts)` glues the pieces back. `sorted(word)` returns the letters as a sorted list, and `''.join(...)` turns them back into text.",
                "javascript": "In JavaScript, `split(' ')` breaks a string into an array and `join('-')` glues it back. Spread a string with `[...word]` to get its letters, then call `sort()` on them.",
                "typescript": "In TypeScript, `split(' ')` gives a `string[]` and the compiler checks everything you do with it. Spread a string with `[...word]` to get its letters, then call `sort()` and `join('')`."},
               ex(go('\twords := strings.Fields("the quick brown fox")\n\tfmt.Println(len(words), strings.Join(words, "-"))\n'
                     '\tletters := []byte("listen")\n\tsort.Slice(letters, func(i, j int) bool { return letters[i] < letters[j] })\n\tfmt.Println(string(letters))\n',
                     '(\n\t"fmt"\n\t"sort"\n\t"strings"\n)'),
                  'words = "the quick brown fox".split()\nprint(len(words), "-".join(words))\nprint("".join(sorted("listen")))\n',
                  'const words = "the quick brown fox".split(" ");\nconsole.log(words.length, words.join("-"));\nconsole.log([..."listen"].sort().join(""));\n'),
               "4 the-quick-brown-fox\neilnst\n",
               [q("What does splitting the line \"a b c\" on spaces give?", "Three pieces: a, b and c", ["One piece: the whole line", "Three numbers"], "Each space marks where one piece ends and the next begins."),
                q("Why does sorting letters help to detect anagrams?", "Anagrams have the same letters, so their sorted forms are equal", ["Sorted words are always shorter", "Sorting removes repeated letters"], "Rearranging letters does not change which letters there are.")],
               "anagram", ["count-words"]),
        lesson("grouping-runs", "Strings and text", "Counting runs of repeated characters",
               "A run is a stretch of the same character, like the three a's in `aaabcc`. To compress a string, walk through it while counting the length of the current run. When the next character is different, or the text ends, write down the character and its count and start counting again.\n\n"
               "The trick is the end of the text: the last run has no different character after it, so handle that case in the same place.",
               {"go": "In Go, indexing a string gives a byte, and `%c` prints a byte as a character. `strings.Builder` is the efficient way to build up the result.",
                "python": "In Python, build the result as a string with `+=` and convert the count with `str(count)`. The standard library also has `itertools.groupby`, which finds runs for you.",
                "javascript": "In JavaScript, `s[i]` is a one-character string, and adding a number to a string joins them as text.",
                "typescript": "In TypeScript, `s[i - 1] + count` joins a string and a number into a string, and the compiler infers the type of `out` from its starting value."},
               ex(go('\ts := "aaabcc"\n\tvar sb strings.Builder\n\tcount := 1\n\tfor i := 1; i <= len(s); i++ {\n\t\tif i < len(s) && s[i] == s[i-1] {\n\t\t\tcount++\n\t\t\tcontinue\n\t\t}\n\t\tsb.WriteString(fmt.Sprintf("%c%d", s[i-1], count))\n\t\tcount = 1\n\t}\n\tfmt.Println(sb.String())\n',
                     '(\n\t"fmt"\n\t"strings"\n)'),
                  's = "aaabcc"\nout = ""\ncount = 1\nfor i in range(1, len(s) + 1):\n    if i < len(s) and s[i] == s[i - 1]:\n        count += 1\n        continue\n    out += s[i - 1] + str(count)\n    count = 1\nprint(out)\n',
                  'const s = "aaabcc";\nlet out = "";\nlet count = 1;\nfor (let i = 1; i <= s.length; i++) {\n  if (i < s.length && s[i] === s[i - 1]) {\n    count++;\n    continue;\n  }\n  out += s[i - 1] + count;\n  count = 1;\n}\nconsole.log(out);\n'),
               "a3b1c2\n",
               [q("When do you write down a letter and its count?", "When the next letter is different or the text ends", ["After every single letter", "Only once, at the end of the text"], "A run is finished exactly when the next character differs, or there is no next character."),
                q("What is \"zz\" compressed this way?", "z2", ["zz", "2z"], "The character comes first and then the length of its run.")],
               "run-length-encoding"),
        lesson("sorting", "Collections", "Sorting",
               "Sorting rearranges a list from smallest to largest. There is one trap: text sorts letter by letter, so `\"10\"` comes before `\"9\"` because the character `1` comes before `9`. Convert text to numbers before you sort numbers.\n\n"
               "Sorting also simplifies puzzles with a few values. If you sort the three sides of a triangle, the longest side is always last, so one comparison tells you whether a triangle can exist.",
               {"go": "In Go, `sort.Ints` and `sort.Strings` sort a slice in place. Use `strconv.Atoi` to turn text into an int.",
                "python": "In Python, `sorted(items)` returns a new sorted list, and `items.sort()` sorts in place. Use `int(text)` to turn text into a number.",
                "javascript": "In JavaScript, `sort()` with no arguments compares items as text, even for numbers! Pass a comparison function such as `(a, b) => a - b` to sort numerically.",
                "typescript": "In TypeScript, `sort()` with no arguments still compares items as text, even for numbers. Pass `(a, b) => a - b` to sort numerically."},
               ex(go('\twords := []string{"10", "9", "2", "33"}\n\tsort.Strings(words)\n\tfmt.Println(strings.Join(words, " "))\n\tnums := []int{10, 9, 2, 33}\n\tsort.Ints(nums)\n\tfmt.Println(nums)\n',
                     '(\n\t"fmt"\n\t"sort"\n\t"strings"\n)'),
                  'print(" ".join(sorted(["10", "9", "2", "33"])))\nprint(sorted([10, 9, 2, 33]))\n',
                  'console.log(["10", "9", "2", "33"].sort().join(" "));\nconsole.log([10, 9, 2, 33].sort((a, b) => a - b).join(" "));\n'),
               {"go": "10 2 33 9\n[2 9 10 33]\n", "python": "10 2 33 9\n[2, 9, 10, 33]\n", "javascript": "10 2 33 9\n2 9 10 33\n", "typescript": "10 2 33 9\n2 9 10 33\n"},
               [q("In text order, which of \"10\" and \"9\" comes first?", "\"10\", because \"1\" comes before \"9\"", ["\"9\", because nine is smaller than ten", "Neither, they are equal"], "Text is compared one character at a time, from the left."),
                q("How do you sort numbers that arrived as text?", "Convert them to numbers first, then sort", ["Sort first, then convert", "They cannot be sorted"], "Once they are numbers, the order is numeric.")],
               "sort-numbers", ["triangle-type"]),
        lesson("running-best", "Collections", "Finding the best so far",
               "You do not need to sort a list to find its largest value. Walk through it once and remember the best so far, replacing it whenever you meet something better.\n\n"
               "The second largest value works the same way with two variables. When a number beats the largest, the old largest becomes the second. When it lies between the two, it replaces the second. Start from the first number of the list rather than 0, because every number might be negative.",
               {"go": "In Go, give `second` a very small starting value such as `-1<<31`, and slice the list with `nums[1:]` to skip the first item you already used.",
                "python": "In Python, `float('-inf')` is smaller than every number, so it makes a safe starting value for `second`. `nums[1:]` is the list without its first item.",
                "javascript": "In JavaScript, `-Infinity` is smaller than every number, so it makes a safe starting value for `second`. `nums.slice(1)` is the array without its first item.",
                "typescript": "In TypeScript, `-Infinity` is a valid `number` and smaller than any other, so it makes a safe starting value. `nums.slice(1)` is the array without its first item."},
               ex(go('\tnums := []int{4, 9, 7, 9, 2}\n\tfirst, second := nums[0], -1<<31\n\tfor _, n := range nums[1:] {\n\t\tif n > first {\n\t\t\tfirst, second = n, first\n\t\t} else if n < first && n > second {\n\t\t\tsecond = n\n\t\t}\n\t}\n\tfmt.Println(first, second)\n'),
                  'nums = [4, 9, 7, 9, 2]\nfirst = nums[0]\nsecond = float("-inf")\nfor n in nums[1:]:\n    if n > first:\n        first, second = n, first\n    elif n < first and n > second:\n        second = n\nprint(first, second)\n',
                  'const nums = [4, 9, 7, 9, 2];\nlet first = nums[0];\nlet second = -Infinity;\nfor (const n of nums.slice(1)) {\n  if (n > first) {\n    second = first;\n    first = n;\n  } else if (n < first && n > second) {\n    second = n;\n  }\n}\nconsole.log(first, second);\n'),
               "9 7\n",
               [q("Why start from the first number instead of 0 when looking for the largest?", "Every number in the list might be negative", ["Zero is not a valid number", "It makes the loop faster"], "A start of 0 would beat a list of negative numbers."),
                q("In the example, why is the second 9 not counted as the second largest?", "It equals the largest, and the answer must be a different value", ["Loops skip repeated numbers", "Because it comes late in the list"], "The checks use n < first, so a copy of the maximum is ignored.")],
               "second-largest", ["min-and-max"]),
        lesson("sets", "Collections", "Sets and removing duplicates",
               "A set stores each value at most once and can answer \"have I seen this?\" almost instantly. A list has to be searched item by item.\n\n"
               "To remove duplicates while keeping the original order, walk through the items and keep each one only the first time you see it, recording what you have seen in a set.",
               {"go": "Go has no built-in set. Use a `map[string]bool`: `seen[w] = true` records a word, and reading a missing key gives `false`.",
                "python": "Python has a built-in `set()`. Use `x in seen` to test and `seen.add(x)` to record. `len(seen)` is the number of different items.",
                "javascript": "JavaScript has `new Set()` with `has` and `add`, and `seen.size` is the number of different items.",
                "typescript": "In TypeScript, `new Set<string>()` tells the compiler what the set holds, so adding a number by mistake is an error."},
               ex(go('\tseen := map[string]bool{}\n\tvar out []string\n\tfor _, w := range strings.Fields("a b a c b") {\n\t\tif !seen[w] {\n\t\t\tseen[w] = true\n\t\t\tout = append(out, w)\n\t\t}\n\t}\n\tfmt.Println(strings.Join(out, " "), len(seen))\n',
                     '(\n\t"fmt"\n\t"strings"\n)'),
                  'seen = set()\nout = []\nfor w in "a b a c b".split():\n    if w not in seen:\n        seen.add(w)\n        out.append(w)\nprint(" ".join(out), len(seen))\n',
                  'const seen = new Set();\nconst out = [];\nfor (const w of "a b a c b".split(" ")) {\n  if (!seen.has(w)) {\n    seen.add(w);\n    out.push(w);\n  }\n}\nconsole.log(out.join(" "), seen.size);\n',
                  'const seen = new Set<string>();\nconst out: string[] = [];\nfor (const w of "a b a c b".split(" ")) {\n  if (!seen.has(w)) {\n    seen.add(w);\n    out.push(w);\n  }\n}\nconsole.log(out.join(" "), seen.size);\n'),
               "a b c 3\n",
               [q("Why is checking a set faster than scanning a list?", "A set finds an item directly instead of looking at every entry", ["A set is always sorted", "A set holds fewer items"], "Sets are built for fast membership tests."),
                q("What does a set do when you add a value it already holds?", "Nothing: it keeps one copy", ["It stores a second copy", "It raises an error"], "Each value is stored at most once.")],
               "remove-duplicates"),
        lesson("decimals", "Numbers", "Decimals and precision",
               "Computers store most decimal fractions as binary approximations, so tiny errors appear: `0.1 + 0.2` is a hair more than `0.3`. Format a number to the decimals you need when you print it, and do not compare calculated decimals with `==`. Check that their difference is smaller than a tolerance instead.\n\n"
               "A temperature converter shows another trap: `c * 9 / 5 + 32` must use decimals. With whole-number division the remainder is thrown away.",
               {"go": "In Go, `a*9/5` with ints throws the remainder away, so use `float64`. Print with `fmt.Printf(\"%.2f\\n\", x)` to show two decimals, and use `math.Abs` for tolerance checks.",
                "python": "In Python, `/` always gives a decimal and `//` divides whole numbers. Format with an f-string such as `f'{x:.2f}'`, and use `abs` for tolerance checks.",
                "javascript": "In JavaScript every number is a 64-bit decimal, and `x.toFixed(2)` rounds to two decimals and returns text. Use `Math.abs` for tolerance checks.",
                "typescript": "In TypeScript there is one `number` type for whole and decimal values, and `x.toFixed(2)` returns text with two decimals. Use `Math.abs` for tolerance checks."},
               ex(go('\ta, b := 0.1, 0.2\n\tsum := a + b\n\tfmt.Println(sum)\n\tfmt.Printf("%.2f\\n", sum)\n\tfmt.Println(math.Abs(sum-0.3) < 1e-9)\n', '(\n\t"fmt"\n\t"math"\n)'),
                  'total = 0.1 + 0.2\nprint(total)\nprint(f"{total:.2f}")\nprint(abs(total - 0.3) < 1e-9)\n',
                  'const total = 0.1 + 0.2;\nconsole.log(total);\nconsole.log(total.toFixed(2));\nconsole.log(Math.abs(total - 0.3) < 1e-9);\n'),
               {"go": "0.30000000000000004\n0.30\ntrue\n", "python": "0.30000000000000004\n0.30\nTrue\n", "javascript": "0.30000000000000004\n0.30\ntrue\n", "typescript": "0.30000000000000004\n0.30\ntrue\n"},
               [q("Why can 0.1 + 0.2 differ slightly from 0.3?", "Computers store most decimals as binary approximations", ["It is a bug in the language", "Decimals cannot be added"], "Many decimal fractions have no exact binary form."),
                q("How should you compare two calculated decimals?", "Check that they differ by less than a small tolerance", ["Always use ==", "Convert both to text first"], "Rounding errors make exact equality unreliable.")],
               "celsius-to-fahrenheit"),
        lesson("divisibility", "Numbers", "Divisibility, GCD and primes",
               "The remainder operator `%` tells you whether one number divides another: `a % b == 0` means `b` divides `a`. Many puzzles are this idea in disguise, such as leap years: a year is divisible by 4, except centuries, unless it is divisible by 400.\n\n"
               "Euclid's algorithm finds the greatest common divisor by replacing the pair `(a, b)` with `(b, a % b)` until `b` is 0. A number is prime when nothing from 2 up to its square root divides it. Any factor above the square root has a partner below it, so testing further would be wasted work.",
               {"go": "In Go, write the loop condition as `d*d <= n` so you never need a square root. Go can swap two values in one line: `a, b = b, a%b`.",
                "python": "In Python, `d * d <= n` avoids a square root as well. Python swaps two values in one line: `a, b = b, a % b`.",
                "javascript": "In JavaScript, `d * d <= n` avoids a square root. Use a temporary variable to swap values safely while you learn.",
                "typescript": "In TypeScript, annotate the parameters and result, as in `function gcd(a: number, b: number): number`, and the compiler checks every call."},
               ex(go('\tfmt.Println(gcd(48, 18), isPrime(29), isPrime(21))\n',
                     top='func gcd(a, b int) int {\n\tfor b != 0 {\n\t\ta, b = b, a%b\n\t}\n\treturn a\n}\n\nfunc isPrime(n int) bool {\n\tif n < 2 {\n\t\treturn false\n\t}\n\tfor d := 2; d*d <= n; d++ {\n\t\tif n%d == 0 {\n\t\t\treturn false\n\t\t}\n\t}\n\treturn true\n}\n\n'),
                  'def gcd(a, b):\n    while b:\n        a, b = b, a % b\n    return a\n\n\ndef is_prime(n):\n    if n < 2:\n        return False\n    d = 2\n    while d * d <= n:\n        if n % d == 0:\n            return False\n        d += 1\n    return True\n\n\nprint(gcd(48, 18), is_prime(29), is_prime(21))\n',
                  'function gcd(a, b) {\n  while (b !== 0) {\n    const t = b;\n    b = a % b;\n    a = t;\n  }\n  return a;\n}\n\nfunction isPrime(n) {\n  if (n < 2) return false;\n  for (let d = 2; d * d <= n; d++) {\n    if (n % d === 0) return false;\n  }\n  return true;\n}\n\nconsole.log(gcd(48, 18), isPrime(29), isPrime(21));\n',
                  'function gcd(a: number, b: number): number {\n  while (b !== 0) {\n    const t = b;\n    b = a % b;\n    a = t;\n  }\n  return a;\n}\n\nfunction isPrime(n: number): boolean {\n  if (n < 2) return false;\n  for (let d = 2; d * d <= n; d++) {\n    if (n % d === 0) return false;\n  }\n  return true;\n}\n\nconsole.log(gcd(48, 18), isPrime(29), isPrime(21));\n'),
               {"go": "6 true false\n", "python": "6 True False\n", "javascript": "6 true false\n", "typescript": "6 true false\n"},
               [q("Why is it enough to test divisors up to the square root of n?", "Any factor above the square root has a partner below it", ["Larger divisors are not allowed", "The square root is always a divisor"], "If n = a x b, one of a and b is at most the square root."),
                q("What is a % b when b divides a exactly?", "0", ["1", "b"], "No remainder is left over.")],
               "prime-check", ["gcd", "leap-year"]),
        lesson("while-state", "Numbers", "Loops that depend on changing state",
               "Use `for` when you know how many repetitions you need. Use a condition loop (`while`) when you stop on a condition, such as \"until the number reaches 1\". Something inside the loop must change the state, or the loop never ends.\n\n"
               "A counter records how many steps were taken. The same pattern converts a number to binary: divide by 2 again and again and collect the remainders. Read backwards, they are the binary digits.",
               {"go": "Go has no `while` keyword. A `for` with only a condition, `for n%2 == 0 { ... }`, is Go's while loop.",
                "python": "In Python, `while n % 2 == 0:` repeats its indented block as long as the condition is true. `//` divides whole numbers.",
                "javascript": "In JavaScript, `while (n % 2 === 0) { ... }` repeats the block as long as the condition is true.",
                "typescript": "In TypeScript, `while (n % 2 === 0) { ... }` works just as in JavaScript, and `let` lets you change the variables it uses."},
               ex(go('\tn, halvings := 40, 0\n\tfor n%2 == 0 {\n\t\tn /= 2\n\t\thalvings++\n\t}\n\tfmt.Println(halvings, n)\n'),
                  'n, halvings = 40, 0\nwhile n % 2 == 0:\n    n //= 2\n    halvings += 1\nprint(halvings, n)\n',
                  'let n = 40;\nlet halvings = 0;\nwhile (n % 2 === 0) {\n  n /= 2;\n  halvings++;\n}\nconsole.log(halvings, n);\n'),
               "3 5\n",
               [q("What can make a while loop run forever?", "Nothing inside it changes the state, so the condition never becomes false", ["Using more than one variable", "A condition that starts out true"], "Each round must move closer to the end."),
                q("When is a while loop a better fit than a for loop?", "When you do not know in advance how many repetitions you need", ["When you want fewer lines of code", "When the loop body is long"], "You stop when a condition is reached, not after a fixed count.")],
               "collatz-steps", ["to-binary"]),
        lesson("nested-loops", "Numbers", "Nested loops and early exits",
               "A loop inside a loop is a nested loop. To count the primes up to `n`, the outer loop visits every number and the inner loop tests its divisors.\n\n"
               "`break` leaves the innermost loop as soon as the answer is known. Without it the program still gives the right answer, but it wastes work. A flag variable such as `prime` carries the inner loop's finding back out to the outer loop.",
               {"go": "In Go, `break` leaves only the innermost `for`. A bool declared in the outer loop body, like `prime := true`, is visible inside the inner loop.",
                "python": "In Python, `break` leaves only the innermost loop. Reset the flag at the top of every outer round.",
                "javascript": "In JavaScript, `break` leaves only the innermost loop. Declare the flag with `let` inside the outer loop so it restarts each round.",
                "typescript": "In TypeScript, `break` leaves only the innermost loop, and `let prime = true` is inferred as a `boolean`."},
               ex(go('\tcount := 0\n\tfor k := 2; k <= 30; k++ {\n\t\tprime := true\n\t\tfor d := 2; d*d <= k; d++ {\n\t\t\tif k%d == 0 {\n\t\t\t\tprime = false\n\t\t\t\tbreak\n\t\t\t}\n\t\t}\n\t\tif prime {\n\t\t\tcount++\n\t\t}\n\t}\n\tfmt.Println(count)\n'),
                  'count = 0\nfor k in range(2, 31):\n    prime = True\n    d = 2\n    while d * d <= k:\n        if k % d == 0:\n            prime = False\n            break\n        d += 1\n    if prime:\n        count += 1\nprint(count)\n',
                  'let count = 0;\nfor (let k = 2; k <= 30; k++) {\n  let prime = true;\n  for (let d = 2; d * d <= k; d++) {\n    if (k % d === 0) {\n      prime = false;\n      break;\n    }\n  }\n  if (prime) count++;\n}\nconsole.log(count);\n'),
               "10\n",
               [q("What does break do inside the inner loop?", "It leaves the inner loop only", ["It stops the whole program", "It ends both loops"], "The outer loop carries on with its next value."),
                q("Why leave the inner loop as soon as a divisor is found?", "The answer is already known, so more testing is wasted work", ["The loop would otherwise give a wrong answer", "The compiler requires it"], "One divisor is enough to show that a number is not prime.")],
               "count-primes"),
        lesson("recursion", "Algorithms", "Recursion",
               "A recursive function solves a problem by calling itself on a smaller version of it. Every recursive function needs a base case: the simplest input, answered directly, which stops the calls. For the factorial, `0! = 1`, and otherwise `n! = n x (n-1)!`. The same shape gives powers: `a^0 = 1` and `a^b = a x a^(b-1)`.\n\n"
               "Recursion is not always the best tool. A plain recursive Fibonacci recomputes the same values again and again and becomes hopelessly slow for `n = 50`. A loop that keeps the last two values does the same job instantly.",
               {"go": "Go's stacks grow as needed, but very deep recursion still uses a lot of memory, so prefer a loop when the depth could reach many thousands.",
                "python": "Python allows only about 1000 nested calls by default, so a loop is safer for big inputs.",
                "javascript": "JavaScript engines limit the call stack too, and a recursion thousands of calls deep can crash with a RangeError. Loops are safer for big inputs.",
                "typescript": "TypeScript compiles to JavaScript, so the same call-stack limit applies: prefer a loop when the depth could reach thousands."},
               ex(go('\tfmt.Println(fact(5), fib(10), power(2, 10))\n',
                     top='func fact(n int) int {\n\tif n <= 1 {\n\t\treturn 1\n\t}\n\treturn n * fact(n-1)\n}\n\nfunc power(a, b int) int {\n\tif b == 0 {\n\t\treturn 1\n\t}\n\treturn a * power(a, b-1)\n}\n\nfunc fib(n int) int {\n\ta, b := 0, 1\n\tfor i := 0; i < n; i++ {\n\t\ta, b = b, a+b\n\t}\n\treturn a\n}\n\n'),
                  'def fact(n):\n    if n <= 1:\n        return 1\n    return n * fact(n - 1)\n\n\ndef power(a, b):\n    if b == 0:\n        return 1\n    return a * power(a, b - 1)\n\n\ndef fib(n):\n    a, b = 0, 1\n    for _ in range(n):\n        a, b = b, a + b\n    return a\n\n\nprint(fact(5), fib(10), power(2, 10))\n',
                  'function fact(n) {\n  if (n <= 1) return 1;\n  return n * fact(n - 1);\n}\n\nfunction power(a, b) {\n  if (b === 0) return 1;\n  return a * power(a, b - 1);\n}\n\nfunction fib(n) {\n  let a = 0, b = 1;\n  for (let i = 0; i < n; i++) {\n    [a, b] = [b, a + b];\n  }\n  return a;\n}\n\nconsole.log(fact(5), fib(10), power(2, 10));\n',
                  'function fact(n: number): number {\n  if (n <= 1) return 1;\n  return n * fact(n - 1);\n}\n\nfunction power(a: number, b: number): number {\n  if (b === 0) return 1;\n  return a * power(a, b - 1);\n}\n\nfunction fib(n: number): number {\n  let a = 0, b = 1;\n  for (let i = 0; i < n; i++) {\n    [a, b] = [b, a + b];\n  }\n  return a;\n}\n\nconsole.log(fact(5), fib(10), power(2, 10));\n'),
               "120 55 1024\n",
               [q("What is a base case?", "The simplest input, answered directly without another call", ["The first call a program makes", "The largest input a function accepts"], "Without a base case the calls never stop."),
                q("Why is plain recursive Fibonacci slow for n = 50?", "It recomputes the same values again and again", ["Recursion is always slow", "The numbers are too large to store"], "A loop that remembers the last two values avoids the repeated work.")],
               "fibonacci", ["factorial", "power"]),
        lesson("kadane", "Algorithms", "Remembering what matters: running totals",
               "Some problems look like they need every possible combination, yet can be solved in one pass by remembering a single running value. Take the maximum subarray: the largest sum of neighbouring numbers.\n\n"
               "Keep two variables. `cur` is the best sum of a run that ends at the current number, and `best` is the best seen so far. For each number `x`, either extend the run (`cur + x`) or start fresh at `x`, whichever is larger: a negative running total only drags the sum down, so drop it. This is called Kadane's algorithm.",
               {"go": "In Go 1.21 and later, `max` and `min` are built in, so `cur = max(x, cur+x)` works directly.",
                "python": "In Python, `max(x, cur + x)` picks the larger value, and `nums[1:]` skips the first number, which already started the run.",
                "javascript": "In JavaScript, `Math.max(x, cur + x)` picks the larger value, and `for (const x of nums.slice(1))` visits every number after the first.",
                "typescript": "In TypeScript, `Math.max` takes numbers and returns a `number`, so `cur` and `best` are inferred as `number`."},
               ex(go('\tnums := []int{2, -1, 2, -1, 3, -9, 2}\n\tcur, best := nums[0], nums[0]\n\tfor _, x := range nums[1:] {\n\t\tcur = max(x, cur+x)\n\t\tbest = max(best, cur)\n\t}\n\tfmt.Println(best)\n'),
                  'nums = [2, -1, 2, -1, 3, -9, 2]\ncur = best = nums[0]\nfor x in nums[1:]:\n    cur = max(x, cur + x)\n    best = max(best, cur)\nprint(best)\n',
                  'const nums = [2, -1, 2, -1, 3, -9, 2];\nlet cur = nums[0];\nlet best = nums[0];\nfor (const x of nums.slice(1)) {\n  cur = Math.max(x, cur + x);\n  best = Math.max(best, cur);\n}\nconsole.log(best);\n'),
               "5\n",
               [q("In the loop, what does cur hold?", "The best sum of a run that ends at the current number", ["The sum of the whole list so far", "The largest single number seen"], "best remembers the winner over all positions."),
                q("Why use max(x, cur + x) instead of always adding x?", "A negative running total should be dropped and the run restarted at x", ["Adding is not allowed for negative numbers", "It makes the loop run fewer times"], "Starting fresh at x beats carrying a loss forward.")],
               "max-subarray"),
    ]

    courses = []
    for lang in LANGS:
        lessons = []
        for ls in LESSONS:
            out = ls["output"][lang] if isinstance(ls["output"], dict) else ls["output"]
            item = L(ls["slug"], ls["module"], ls["title"], ls["text"] + "\n\n" + ls["notes"][lang],
                     ls["examples"][lang], out, ls["quiz"], ls["challenge"])
            item["more"] = ls["more"]
            lessons.append(item)
        courses.append({"slug": f"{lang}-intermediate", "language": lang, "level": "intermediate",
                        "title": f"{NAMES[lang]} Intermediate: Algorithms and Data",
                        "summary": SUMMARY[lang], "lessons": lessons})
    return courses
