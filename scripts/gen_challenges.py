#!/usr/bin/env python3
"""Regenerates database/seeds/challenges.json. Expected outputs come from the
oracle below; the four reference solutions are checked against them separately
(SANDBOX_TESTS=1 go test ./internal/app)."""
import json, pathlib, re, collections

GO = lambda body, imports='"fmt"': f"package main\n\nimport (\n\t{imports}\n)\n\nfunc main() {{\n{body}\n}}\n"
GOLINE = '"bufio"\n\t"fmt"\n\t"os"\n\t"strings"'
READ = '\ts, _ := bufio.NewReader(os.Stdin).ReadString(\'\\n\')\n\ts = strings.TrimRight(s, "\\r\\n")\n'
JS = "const input = require('fs').readFileSync(0, 'utf8').replace(/\\r?\\n$/, '');\n"
TS = "import { readFileSync } from 'fs';\nconst input: string = readFileSync(0, 'utf8').replace(/\\r?\\n$/, '');\n"

STARTERS = {
  "go": 'package main\n\nimport "fmt"\n\nfunc main() {\n\t// Read the input, then print your answer.\n\tfmt.Println()\n}\n',
  "python": "# Read the input with input(), then print your answer.\n",
  "javascript": JS + "// Print your answer with console.log.\n",
  "typescript": TS + "// Print your answer with console.log.\n",
}

def c(slug, title, diff, cat, xp, statement, inp, outp, hints, oracle, inputs, sol, checker="lines"):
    tests = [{"input": i, "expected": oracle(i), "hidden": n >= 2} for n, i in enumerate(inputs)]
    return {"slug": slug, "title": title, "difficulty": diff, "category": cat, "xp": xp, "checker": checker,
            "body": {"statement": statement, "inputSpec": inp, "outputSpec": outp, "hints": hints, "starters": STARTERS},
            "tests": tests, "solutions": sol}

def js(code):  # the same logic in JavaScript and TypeScript
    return {"javascript": JS + code, "typescript": TS + code.replace("(x =>", "((x: string) =>")}

def sols(go, py, j, t=None):
    return {"go": go, "python": py, "javascript": JS + j, "typescript": TS + (t or j)}

def fizz(i):
    return "\n".join("Fizz" * (k % 3 == 0) + "Buzz" * (k % 5 == 0) or str(k) for k in range(1, int(i) + 1))

def brackets(s):
    st = []
    for ch in s:
        if ch in "([{": st.append(ch)
        elif not st or "([{".index(st.pop()) != ")]}".index(ch): return "no"
    return "no" if st else "yes"

def freq(s):
    n = collections.Counter(s.split())
    return "\n".join(f"{w} {k}" for w, k in sorted(n.items(), key=lambda p: (-p[1], p[0])))

CH = [
 c("sum-two-numbers", "Sum of Two Numbers", "beginner", "Variables", 10,
   "Add two whole numbers.", "One line with two integers a and b, separated by a space. |a|, |b| ≤ 1,000,000,000.", "Their sum.",
   ["Split the line on spaces.", "Convert each part to a number before adding."],
   lambda i: str(sum(map(int, i.split()))), ["2 3", "10 -4", "0 0", "1000000000 1000000000", "-7 -8"],
   sols(GO("\tvar a, b int\n\tfmt.Scan(&a, &b)\n\tfmt.Println(a + b)"), "a, b = map(int, input().split())\nprint(a + b)\n",
        "const [a, b] = input.split(' ').map(Number);\nconsole.log(a + b);\n")),
 c("fizzbuzz", "FizzBuzz", "beginner", "Loops", 15,
   "Print the numbers from 1 to n, one per line. Print Fizz for multiples of 3, Buzz for multiples of 5 and FizzBuzz for multiples of both.",
   "One integer n, 1 ≤ n ≤ 1000.", "n lines.", ["Test for 15 before 3 and 5."], fizz, ["5", "15", "1", "30", "100"],
   sols(GO('\tvar n int\n\tfmt.Scan(&n)\n\tfor i := 1; i <= n; i++ {\n\t\tswitch {\n\t\tcase i%15 == 0:\n\t\t\tfmt.Println("FizzBuzz")\n\t\tcase i%3 == 0:\n\t\t\tfmt.Println("Fizz")\n\t\tcase i%5 == 0:\n\t\t\tfmt.Println("Buzz")\n\t\tdefault:\n\t\t\tfmt.Println(i)\n\t\t}\n\t}'),
        "for i in range(1, int(input()) + 1):\n    print('Fizz' * (i % 3 == 0) + 'Buzz' * (i % 5 == 0) or i)\n",
        "for (let i = 1; i <= Number(input); i++) {\n  console.log((i % 3 ? '' : 'Fizz') + (i % 5 ? '' : 'Buzz') || i);\n}\n")),
 c("reverse-string", "Reverse a String", "beginner", "Strings", 10,
   "Print the line of text backwards.", "One line of up to 1000 ASCII characters.", "The reversed line.",
   ["Walk from the last character to the first."], lambda i: i[::-1], ["hello", "GoForge Academy", "a", "racecar", "12345 !?"],
   sols(GO(READ + "\tr := []rune(s)\n\tfor i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {\n\t\tr[i], r[j] = r[j], r[i]\n\t}\n\tfmt.Println(string(r))", GOLINE),
        "print(input()[::-1])\n", "console.log([...input].reverse().join(''));\n")),
 c("largest-number", "Largest Number", "easy", "Arrays", 20,
   "Find the largest number in a list.", "One line of 1 to 1000 integers separated by spaces.", "The largest one.",
   ["Start with the first value, not zero: every number may be negative."],
   lambda i: str(max(map(int, i.split()))), ["3 9 2", "-5 -2 -9", "7", "1 1 1", "100 -100 50 99"],
   sols(GO("\tvar best, x int\n\tfmt.Scan(&best)\n\tfor {\n\t\tif _, err := fmt.Scan(&x); err != nil {\n\t\t\tbreak\n\t\t}\n\t\tbest = max(best, x)\n\t}\n\tfmt.Println(best)"),
        "print(max(map(int, input().split())))\n", "console.log(Math.max(...input.split(' ').map(Number)));\n")),
 c("count-vowels", "Count the Vowels", "easy", "Strings", 20,
   "Count the vowels (a, e, i, o, u, upper or lower case) in a line.", "One line of text.", "The number of vowels.",
   ["Lower-case the text first."], lambda i: str(sum(ch in "aeiou" for ch in i.lower())), ["Hello World", "PROGRAMMING", "rhythm", "aeiouAEIOU", "Nairobi is sunny"],
   sols(GO(READ + '\tn := 0\n\tfor _, c := range strings.ToLower(s) {\n\t\tif strings.ContainsRune("aeiou", c) {\n\t\t\tn++\n\t\t}\n\t}\n\tfmt.Println(n)', GOLINE),
        "print(sum(c in 'aeiou' for c in input().lower()))\n", "console.log((input.match(/[aeiou]/gi) || []).length);\n")),
 c("average", "Average Score", "easy", "Functions", 20,
   "Compute the average of some scores. Answers within 0.000001 are accepted.", "One line of integers separated by spaces.", "The average.",
   ["Use floating-point division."], lambda i: str(sum(map(int, i.split())) / len(i.split())), ["2 4 6", "1 2", "10", "1 1 2", "100 0 0"],
   sols(GO("\tsum, n, x := 0, 0, 0\n\tfor {\n\t\tif _, err := fmt.Scan(&x); err != nil {\n\t\t\tbreak\n\t\t}\n\t\tsum += x\n\t\tn++\n\t}\n\tfmt.Println(float64(sum) / float64(n))"),
        "a = list(map(int, input().split()))\nprint(sum(a) / len(a))\n",
        "const a = input.split(' ').map(Number);\nconsole.log(a.reduce((s, x) => s + x, 0) / a.length);\n"), checker="float"),
 c("balanced-brackets", "Balanced Brackets", "intermediate", "Data structures", 40,
   "Decide whether every bracket is closed by the matching bracket in the right order.", "One non-empty line containing only ()[]{}.", "yes or no.",
   ["Use a stack."], brackets, ["([]{})", "([)]", "((", "}{", "{[()()]}"],
   sols(GO("\tvar s string\n\tfmt.Scan(&s)\n\tst := []rune{}\n\tpair := map[rune]rune{')': '(', ']': '[', '}': '{'}\n\tfor _, c := range s {\n\t\topen, closing := pair[c]\n\t\tif !closing {\n\t\t\tst = append(st, c)\n\t\t} else if len(st) == 0 || st[len(st)-1] != open {\n\t\t\tfmt.Println(\"no\")\n\t\t\treturn\n\t\t} else {\n\t\t\tst = st[:len(st)-1]\n\t\t}\n\t}\n\tif len(st) == 0 {\n\t\tfmt.Println(\"yes\")\n\t} else {\n\t\tfmt.Println(\"no\")\n\t}"),
        "st = []\nfor c in input():\n    if c in '([{':\n        st.append(c)\n    elif not st or st.pop() + c not in ('()', '[]', '{}'):\n        print('no')\n        break\nelse:\n    print('no' if st else 'yes')\n",
        "const st = [];\nlet ok = true;\nfor (const c of input) {\n  if ('([{'.includes(c)) st.push(c);\n  else if (!['()', '[]', '{}'].includes(st.pop() + c)) ok = false;\n}\nconsole.log(ok && st.length === 0 ? 'yes' : 'no');\n",
        "const st: string[] = [];\nlet ok = true;\nfor (const c of input) {\n  if ('([{'.includes(c)) st.push(c);\n  else if (!['()', '[]', '{}'].includes(st.pop() + c)) ok = false;\n}\nconsole.log(ok && st.length === 0 ? 'yes' : 'no');\n")),
 c("word-frequency", "Word Frequency", "intermediate", "Data structures", 40,
   "Count how often each word appears. Print most frequent first; break ties alphabetically.", "One line of lower-case words separated by single spaces.", "One `word count` pair per line.",
   ["Use a map or dictionary, then sort its entries."], freq, ["b a b c a b", "one", "z y x", "go go py py js", "the cat the dog the end"],
   sols(GO(READ + '\tn := map[string]int{}\n\tfor _, w := range strings.Fields(s) {\n\t\tn[w]++\n\t}\n\tkeys := []string{}\n\tfor w := range n {\n\t\tkeys = append(keys, w)\n\t}\n\tsort.Slice(keys, func(i, j int) bool {\n\t\tif n[keys[i]] != n[keys[j]] {\n\t\t\treturn n[keys[i]] > n[keys[j]]\n\t\t}\n\t\treturn keys[i] < keys[j]\n\t})\n\tfor _, w := range keys {\n\t\tfmt.Println(w, n[w])\n\t}', GOLINE + '\n\t"sort"'),
        "from collections import Counter\nfor w, k in sorted(Counter(input().split()).items(), key=lambda p: (-p[1], p[0])):\n    print(w, k)\n",
        "const n: Record<string, number> = {};\nfor (const w of input.split(' ')) n[w] = (n[w] || 0) + 1;\nfor (const w of Object.keys(n).sort((a, b) => n[b] - n[a] || (a < b ? -1 : 1))) console.log(w, n[w]);\n".replace("const n: Record<string, number> = {};", "const n = {};"),
        "const n: Record<string, number> = {};\nfor (const w of input.split(' ')) n[w] = (n[w] || 0) + 1;\nfor (const w of Object.keys(n).sort((a, b) => n[b] - n[a] || (a < b ? -1 : 1))) console.log(w, n[w]);\n")),
]

import math
def isprime(n):
    return "yes" if n > 1 and all(n % d for d in range(2, int(n ** 0.5) + 1)) else "no"
def fibo(n):
    a, b = 0, 1
    for _ in range(n): a, b = b, a + b
    return a

CH += [
 c("even-or-odd", "Even or Odd", "beginner", "Conditions", 10, "Say whether a whole number is even or odd.", "One integer n, |n| ≤ 1,000,000.", "even or odd.",
   ["An even number leaves remainder 0 when divided by 2."], lambda i: "even" if int(i) % 2 == 0 else "odd", ["4", "7", "0", "-3", "-8"],
   sols(GO('\tvar n int\n\tfmt.Scan(&n)\n\tif n%2 == 0 {\n\t\tfmt.Println("even")\n\t} else {\n\t\tfmt.Println("odd")\n\t}'),
        "print('even' if int(input()) % 2 == 0 else 'odd')\n", "console.log(Number(input) % 2 === 0 ? 'even' : 'odd');\n")),
 c("factorial", "Factorial", "easy", "Loops", 20, "Print n! (n factorial): the product of 1 × 2 × … × n. 0! is 1.", "One integer n, 0 ≤ n ≤ 15.", "n!",
   ["Start with 1 and multiply by each number up to n."], lambda i: str(math.factorial(int(i))), ["5", "0", "10", "15", "1"],
   sols(GO('\tvar n int\n\tfmt.Scan(&n)\n\tr := 1\n\tfor i := 2; i <= n; i++ {\n\t\tr *= i\n\t}\n\tfmt.Println(r)'),
        "r = 1\nfor i in range(2, int(input()) + 1):\n    r *= i\nprint(r)\n", "let r = 1;\nfor (let i = 2; i <= Number(input); i++) r *= i;\nconsole.log(r);\n")),
 c("palindrome", "Palindrome", "easy", "Strings", 20, "Decide whether the line reads the same forwards and backwards. Compare exactly: case and spaces matter.", "One line of up to 1000 ASCII characters.", "yes or no.",
   ["Compare the text with its reverse."], lambda i: "yes" if i == i[::-1] else "no", ["racecar", "hello", "a", "abBA", "step on no pets"],
   sols(GO(READ + '\tr := []rune(s)\n\tfor i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {\n\t\tif r[i] != r[j] {\n\t\t\tfmt.Println("no")\n\t\t\treturn\n\t\t}\n\t}\n\tfmt.Println("yes")', GOLINE),
        "s = input()\nprint('yes' if s == s[::-1] else 'no')\n", "console.log([...input].reverse().join('') === input ? 'yes' : 'no');\n")),
 c("gcd", "Greatest Common Divisor", "easy", "Functions", 25, "Find the largest number that divides both a and b.", "One line with two positive integers up to 1,000,000,000.", "Their greatest common divisor.",
   ["Euclid: gcd(a, b) = gcd(b, a mod b), and gcd(a, 0) = a."], lambda i: str(math.gcd(*map(int, i.split()))), ["12 18", "17 5", "100 10", "1000000000 999999999", "7 7"],
   sols(GO('\tvar a, b int\n\tfmt.Scan(&a, &b)\n\tfor b != 0 {\n\t\ta, b = b, a%b\n\t}\n\tfmt.Println(a)'),
        "a, b = map(int, input().split())\nwhile b:\n    a, b = b, a % b\nprint(a)\n", "let [a, b] = input.split(' ').map(Number);\nwhile (b) [a, b] = [b, a % b];\nconsole.log(a);\n")),
 c("prime-check", "Prime Check", "intermediate", "Algorithms", 35, "Decide whether n is a prime number (greater than 1 with no divisors other than 1 and itself).", "One integer n, 0 ≤ n ≤ 1,000,000.", "yes or no.",
   ["You only need to test divisors up to the square root of n."], lambda i: isprime(int(i)), ["7", "1", "97", "999983", "1000000"],
   sols(GO('\tvar n int\n\tfmt.Scan(&n)\n\tif n < 2 {\n\t\tfmt.Println("no")\n\t\treturn\n\t}\n\tfor d := 2; d*d <= n; d++ {\n\t\tif n%d == 0 {\n\t\t\tfmt.Println("no")\n\t\t\treturn\n\t\t}\n\t}\n\tfmt.Println("yes")'),
        "n = int(input())\nprint('yes' if n > 1 and all(n % d for d in range(2, int(n ** 0.5) + 1)) else 'no')\n",
        "const n = Number(input);\nlet prime = n > 1;\nfor (let d = 2; d * d <= n; d++) if (n % d === 0) prime = false;\nconsole.log(prime ? 'yes' : 'no');\n")),
 c("fibonacci", "Fibonacci Number", "intermediate", "Recursion", 35, "Print the nth Fibonacci number, where F(0) = 0, F(1) = 1 and F(n) = F(n-1) + F(n-2).", "One integer n, 0 ≤ n ≤ 50.", "F(n).",
   ["A loop that keeps the last two values is fast. Plain recursion is far too slow for n = 50."], lambda i: str(fibo(int(i))), ["10", "0", "1", "50", "30"],
   sols(GO('\tvar n int\n\tfmt.Scan(&n)\n\ta, b := 0, 1\n\tfor i := 0; i < n; i++ {\n\t\ta, b = b, a+b\n\t}\n\tfmt.Println(a)'),
        "a, b = 0, 1\nfor _ in range(int(input())):\n    a, b = b, a + b\nprint(a)\n", "let a = 0, b = 1;\nfor (let i = 0; i < Number(input); i++) [a, b] = [b, a + b];\nconsole.log(a);\n")),
 c("sort-numbers", "Sort Numbers", "intermediate", "Arrays", 30, "Sort a list of integers from smallest to largest.", "One line of 1 to 1000 integers separated by spaces.", "The sorted integers on one line, separated by spaces.",
   ["Convert to numbers before sorting, or 10 will sort before 9."], lambda i: " ".join(map(str, sorted(map(int, i.split())))), ["3 1 2", "5", "10 9 -1 0", "2 2 1 1", "100 -100 50 -50 0"],
   sols(GO('\tvar nums []int\n\tfor {\n\t\tvar x int\n\t\tif _, err := fmt.Scan(&x); err != nil {\n\t\t\tbreak\n\t\t}\n\t\tnums = append(nums, x)\n\t}\n\tsort.Ints(nums)\n\tfor i, x := range nums {\n\t\tif i > 0 {\n\t\t\tfmt.Print(" ")\n\t\t}\n\t\tfmt.Print(x)\n\t}\n\tfmt.Println()', '"fmt"\n\t"sort"'),
        "print(*sorted(map(int, input().split())))\n", "console.log(input.split(' ').map(Number).sort((a, b) => a - b).join(' '));\n")),
 c("digit-sum", "Sum of Digits", "easy", "Strings", 20, "Add up the digits of a non-negative integer.", "One non-negative integer of up to 18 digits.", "The sum of its digits.",
   ["Treat the number as text and add each character as a digit."], lambda i: str(sum(map(int, i))), ["123", "0", "999999999999999999", "1000", "40302"],
   sols(GO('\tvar s string\n\tfmt.Scan(&s)\n\tt := 0\n\tfor _, c := range s {\n\t\tt += int(c - \'0\')\n\t}\n\tfmt.Println(t)'),
        "print(sum(map(int, input())))\n", "console.log([...input].reduce((t, c) => t + Number(c), 0));\n")),
]

out = pathlib.Path(__file__).parent.parent / "database/seeds/challenges.json"
out.write_text(json.dumps(CH, indent=1, ensure_ascii=False) + "\n")
print(len(CH), "challenges")
