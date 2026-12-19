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

def leap(y):
    return "yes" if y % 4 == 0 and (y % 100 != 0 or y % 400 == 0) else "no"

def tri(i):
    a, b, c = sorted(map(int, i.split()))
    if a + b <= c: return "invalid"
    if a == c: return "equilateral"
    if a == b or b == c: return "isosceles"
    return "scalene"

def collatz(n):
    k = 0
    while n != 1:
        n = n // 2 if n % 2 == 0 else 3 * n + 1
        k += 1
    return k

def rle(s):
    out, i = "", 0
    while i < len(s):
        j = i
        while j < len(s) and s[j] == s[i]: j += 1
        out += f"{s[i]}{j - i}"
        i = j
    return out

def maxsub(i):
    a = list(map(int, i.split()))
    return str(max(sum(a[x:y]) for x in range(len(a)) for y in range(x + 1, len(a) + 1)))

CH += [
 c("celsius-to-fahrenheit", "Celsius to Fahrenheit", "beginner", "Variables", 10,
   "Convert a temperature from Celsius to Fahrenheit with F = C × 9 / 5 + 32. Answers within 0.000001 are accepted.",
   "One integer C, -300 ≤ C ≤ 1000.", "The temperature in Fahrenheit.", ["Use floating-point numbers, not whole-number division."],
   lambda i: str(int(i) * 9 / 5 + 32), ["0", "100", "-40", "37", "-273"],
   sols(GO("\tvar c float64\n\tfmt.Scan(&c)\n\tfmt.Println(c*9/5 + 32)"), "print(int(input()) * 9 / 5 + 32)\n", "console.log(Number(input) * 9 / 5 + 32);\n"), checker="float"),
 c("leap-year", "Leap Year", "beginner", "Conditions", 15,
   "A year is a leap year if it is divisible by 4, except years divisible by 100, unless they are also divisible by 400. Say whether the year is a leap year.",
   "One integer year, 1 ≤ year ≤ 9999.", "yes or no.", ["Check the 400 rule first, or combine the three rules with && and ||."],
   lambda i: leap(int(i)), ["2024", "1900", "2000", "2023", "1600", "2100"],
   sols(GO('\tvar y int\n\tfmt.Scan(&y)\n\tif y%4 == 0 && (y%100 != 0 || y%400 == 0) {\n\t\tfmt.Println("yes")\n\t} else {\n\t\tfmt.Println("no")\n\t}'),
        "y = int(input())\nprint('yes' if y % 4 == 0 and (y % 100 != 0 or y % 400 == 0) else 'no')\n",
        "const y = Number(input);\nconsole.log(y % 4 === 0 && (y % 100 !== 0 || y % 400 === 0) ? 'yes' : 'no');\n")),
 c("count-words", "Count the Words", "beginner", "Strings", 15,
   "Count the words in a line. Words are separated by single spaces.", "One line of 1 to 100 words.", "The number of words.",
   ["Split the line on spaces and count the pieces."], lambda i: str(len(i.split())), ["hello world", "one", "the quick brown fox jumps", "a b c d e f g h i j", "Go is fun to learn"],
   sols(GO(READ + "\tfmt.Println(len(strings.Fields(s)))", GOLINE), "print(len(input().split()))\n", "console.log(input.split(' ').length);\n")),
 c("min-and-max", "Smallest and Largest", "easy", "Arrays", 20,
   "Find the smallest and the largest number in a list.", "One line of 1 to 1000 integers separated by spaces.", "The smallest, a space, then the largest.",
   ["Track both values while you walk through the list."], lambda i: f"{min(map(int, i.split()))} {max(map(int, i.split()))}", ["3 9 2", "-5 -2 -9", "7", "100 -100 50 99", "4 4 4"],
   sols(GO("\tvar lo, hi, x int\n\tfmt.Scan(&lo)\n\thi = lo\n\tfor {\n\t\tif _, err := fmt.Scan(&x); err != nil {\n\t\t\tbreak\n\t\t}\n\t\tlo = min(lo, x)\n\t\thi = max(hi, x)\n\t}\n\tfmt.Println(lo, hi)"),
        "a = list(map(int, input().split()))\nprint(min(a), max(a))\n", "const a = input.split(' ').map(Number);\nconsole.log(Math.min(...a), Math.max(...a));\n")),
 c("second-largest", "Second Largest", "easy", "Arrays", 25,
   "Print the second largest distinct value in a list. The list always has at least two different values.", "One line of 2 to 1000 integers separated by spaces.", "The second largest distinct value.",
   ["Remove duplicates first, or skip every value equal to the maximum."], lambda i: str(sorted(set(map(int, i.split())))[-2]), ["3 1 2", "5 5 4", "-1 -2 -3", "9 9 9 1", "10 20 20 30 30"],
   sols(GO('\tvar nums []int\n\tfor {\n\t\tvar x int\n\t\tif _, err := fmt.Scan(&x); err != nil {\n\t\t\tbreak\n\t\t}\n\t\tnums = append(nums, x)\n\t}\n\tsort.Sort(sort.Reverse(sort.IntSlice(nums)))\n\tfor _, x := range nums {\n\t\tif x != nums[0] {\n\t\t\tfmt.Println(x)\n\t\t\treturn\n\t\t}\n\t}', '"fmt"\n\t"sort"'),
        "print(sorted(set(map(int, input().split())))[-2])\n",
        "const s = [...new Set(input.split(' ').map(Number))].sort((a, b) => a - b);\nconsole.log(s[s.length - 2]);\n")),
 c("power", "Power", "easy", "Loops", 20,
   "Print a raised to the power b, using a loop.", "One line with two integers a and b, 0 ≤ a ≤ 10 and 0 ≤ b ≤ 15.", "a to the power b.",
   ["Start with 1 and multiply by a, b times. Anything to the power 0 is 1."], lambda i: str(int(i.split()[0]) ** int(i.split()[1])), ["2 10", "5 0", "10 15", "0 3", "7 4"],
   sols(GO("\tvar a, b int\n\tfmt.Scan(&a, &b)\n\tr := 1\n\tfor i := 0; i < b; i++ {\n\t\tr *= a\n\t}\n\tfmt.Println(r)"),
        "a, b = map(int, input().split())\nr = 1\nfor _ in range(b):\n    r *= a\nprint(r)\n",
        "const [a, b] = input.split(' ').map(Number);\nlet r = 1;\nfor (let i = 0; i < b; i++) r *= a;\nconsole.log(r);\n")),
 c("to-binary", "Decimal to Binary", "easy", "Algorithms", 25,
   "Write a non-negative integer in binary, without leading zeros.", "One integer n, 0 ≤ n ≤ 1,000,000,000.", "n in binary.",
   ["Divide by 2 repeatedly and collect the remainders, last one first."], lambda i: bin(int(i))[2:], ["5", "0", "255", "1000000000", "1"],
   sols(GO('\tvar n int64\n\tfmt.Scan(&n)\n\tfmt.Println(strconv.FormatInt(n, 2))', '"fmt"\n\t"strconv"'), "print(bin(int(input()))[2:])\n", "console.log(Number(input).toString(2));\n")),
 c("anagram", "Anagram Check", "intermediate", "Strings", 30,
   "Two words are anagrams if one can be rearranged into the other. Case matters.", "One line with two words of lower-case or upper-case letters, separated by a space.", "yes or no.",
   ["Sort the letters of both words and compare them."], lambda i: "yes" if sorted(i.split()[0]) == sorted(i.split()[1]) else "no", ["listen silent", "abc abd", "a a", "Listen silent", "aabb baba"],
   sols(GO('\tvar a, b string\n\tfmt.Scan(&a, &b)\n\tx, y := []byte(a), []byte(b)\n\tsort.Slice(x, func(i, j int) bool { return x[i] < x[j] })\n\tsort.Slice(y, func(i, j int) bool { return y[i] < y[j] })\n\tif string(x) == string(y) {\n\t\tfmt.Println("yes")\n\t} else {\n\t\tfmt.Println("no")\n\t}', '"fmt"\n\t"sort"'),
        "a, b = input().split()\nprint('yes' if sorted(a) == sorted(b) else 'no')\n",
        "const [a, b] = input.split(' ');\nconst norm = (w) => [...w].sort().join('');\nconsole.log(norm(a) === norm(b) ? 'yes' : 'no');\n",
        "const [a, b] = input.split(' ');\nconst norm = (w: string) => [...w].sort().join('');\nconsole.log(norm(a) === norm(b) ? 'yes' : 'no');\n")),
 c("remove-duplicates", "Remove Duplicates", "intermediate", "Arrays", 30,
   "Remove repeated numbers from a list, keeping the first time each one appears.", "One line of 1 to 1000 integers separated by spaces.", "The remaining numbers on one line, separated by spaces.",
   ["Remember the numbers you have already printed in a set or map."], lambda i: " ".join(dict.fromkeys(i.split())), ["1 2 2 3 1", "5", "4 4 4 4", "3 -1 3 -1 0", "9 8 7 9 8 7 6"],
   sols(GO('\tseen := map[string]bool{}\n\tvar out []string\n\tvar w string\n\tfor {\n\t\tif _, err := fmt.Scan(&w); err != nil {\n\t\t\tbreak\n\t\t}\n\t\tif !seen[w] {\n\t\t\tseen[w] = true\n\t\t\tout = append(out, w)\n\t\t}\n\t}\n\tfmt.Println(strings.Join(out, " "))', '"fmt"\n\t"strings"'),
        "print(*dict.fromkeys(input().split()))\n", "console.log([...new Set(input.split(' '))].join(' '));\n")),
 c("triangle-type", "Triangle Type", "easy", "Conditions", 25,
   "Classify a triangle from its three side lengths: equilateral (all equal), isosceles (exactly two equal) or scalene (none equal). If the sides cannot form a triangle (the two shorter sides add up to no more than the longest), print invalid.",
   "One line with three positive integers up to 1,000,000.", "equilateral, isosceles, scalene or invalid.", ["Sort the three sides first, then test the longest against the sum of the other two."],
   tri, ["3 3 3", "3 3 5", "3 4 5", "1 2 3", "5 5 1", "10 6 6"],
   sols(GO('\ts := make([]int, 3)\n\tfmt.Scan(&s[0], &s[1], &s[2])\n\tsort.Ints(s)\n\ta, b, c := s[0], s[1], s[2]\n\tswitch {\n\tcase a+b <= c:\n\t\tfmt.Println("invalid")\n\tcase a == c:\n\t\tfmt.Println("equilateral")\n\tcase a == b || b == c:\n\t\tfmt.Println("isosceles")\n\tdefault:\n\t\tfmt.Println("scalene")\n\t}', '"fmt"\n\t"sort"'),
        "a, b, c = sorted(map(int, input().split()))\nif a + b <= c:\n    print('invalid')\nelif a == c:\n    print('equilateral')\nelif a == b or b == c:\n    print('isosceles')\nelse:\n    print('scalene')\n",
        "const [a, b, c] = input.split(' ').map(Number).sort((x, y) => x - y);\nif (a + b <= c) console.log('invalid');\nelse if (a === c) console.log('equilateral');\nelse if (a === b || b === c) console.log('isosceles');\nelse console.log('scalene');\n")),
 c("count-primes", "Count the Primes", "intermediate", "Algorithms", 40,
   "Count the prime numbers from 2 up to and including n.", "One integer n, 0 ≤ n ≤ 10,000.", "The number of primes ≤ n.",
   ["Test each number with trial division up to its square root."], lambda i: str(sum(isprime(k) == "yes" for k in range(2, int(i) + 1))), ["10", "0", "2", "10000", "100"],
   sols(GO('\tvar n int\n\tfmt.Scan(&n)\n\tcount := 0\n\tfor k := 2; k <= n; k++ {\n\t\tprime := true\n\t\tfor d := 2; d*d <= k; d++ {\n\t\t\tif k%d == 0 {\n\t\t\t\tprime = false\n\t\t\t\tbreak\n\t\t\t}\n\t\t}\n\t\tif prime {\n\t\t\tcount++\n\t\t}\n\t}\n\tfmt.Println(count)'),
        "n = int(input())\nprint(sum(all(k % d for d in range(2, int(k ** 0.5) + 1)) for k in range(2, n + 1)))\n",
        "const n = Number(input);\nlet count = 0;\nfor (let k = 2; k <= n; k++) {\n  let prime = true;\n  for (let d = 2; d * d <= k; d++) if (k % d === 0) { prime = false; break; }\n  if (prime) count++;\n}\nconsole.log(count);\n")),
 c("collatz-steps", "Collatz Steps", "intermediate", "Loops", 35,
   "Start with n. While n is not 1: if n is even, halve it; otherwise replace it with 3n + 1. Print how many steps it takes to reach 1.", "One integer n, 1 ≤ n ≤ 1,000,000.", "The number of steps.",
   ["Use a while loop and a counter."], lambda i: str(collatz(int(i))), ["6", "1", "27", "837799", "97"],
   sols(GO("\tvar n int\n\tfmt.Scan(&n)\n\tsteps := 0\n\tfor n != 1 {\n\t\tif n%2 == 0 {\n\t\t\tn /= 2\n\t\t} else {\n\t\t\tn = 3*n + 1\n\t\t}\n\t\tsteps++\n\t}\n\tfmt.Println(steps)"),
        "n = int(input())\nsteps = 0\nwhile n != 1:\n    n = n // 2 if n % 2 == 0 else 3 * n + 1\n    steps += 1\nprint(steps)\n",
        "let n = Number(input), steps = 0;\nwhile (n !== 1) {\n  n = n % 2 === 0 ? n / 2 : 3 * n + 1;\n  steps++;\n}\nconsole.log(steps);\n")),
 c("run-length-encoding", "Run-Length Encoding", "intermediate", "Strings", 35,
   "Compress a line by replacing each run of the same character with the character followed by the length of the run.", "One line of 1 to 1000 lower-case letters.", "The encoded line.",
   ["Count how many times the current letter repeats before it changes."], rle, ["aaabcc", "a", "abc", "zzzzzzzzzzzz", "aabbaa"],
   sols(GO(READ + '\tr := []rune(s)\n\tvar sb strings.Builder\n\tfor i := 0; i < len(r); {\n\t\tj := i\n\t\tfor j < len(r) && r[j] == r[i] {\n\t\t\tj++\n\t\t}\n\t\tsb.WriteString(fmt.Sprintf("%c%d", r[i], j-i))\n\t\ti = j\n\t}\n\tfmt.Println(sb.String())', GOLINE),
        "from itertools import groupby\nprint(''.join(f'{k}{len(list(g))}' for k, g in groupby(input())))\n",
        "console.log(input.replace(/(.)\\1*/g, (m, c) => c + m.length));\n",
        "console.log(input.replace(/(.)\\1*/g, (m: string, c: string) => c + m.length));\n")),
 c("max-subarray", "Maximum Subarray Sum", "advanced", "Algorithms", 60,
   "Find the largest sum of any non-empty run of neighbouring numbers in a list.", "One line of 1 to 200 integers separated by spaces, each between -1000 and 1000.", "The largest sum.",
   ["Kadane's idea: the best run ending here is either this number alone or this number added to the best run ending at the previous one."], maxsub,
   ["-2 1 -3 4 -1 2 1 -5 4", "5", "-3 -1 -2", "1 2 3 4", "2 -1 2 -1 2 -10 5"],
   sols(GO("\tvar x, cur, best int\n\tfirst := true\n\tfor {\n\t\tif _, err := fmt.Scan(&x); err != nil {\n\t\t\tbreak\n\t\t}\n\t\tif first {\n\t\t\tcur, best, first = x, x, false\n\t\t\tcontinue\n\t\t}\n\t\tcur = max(x, cur+x)\n\t\tbest = max(best, cur)\n\t}\n\tfmt.Println(best)"),
        "a = list(map(int, input().split()))\ncur = best = a[0]\nfor x in a[1:]:\n    cur = max(x, cur + x)\n    best = max(best, cur)\nprint(best)\n",
        "const a = input.split(' ').map(Number);\nlet cur = a[0], best = a[0];\nfor (const x of a.slice(1)) {\n  cur = Math.max(x, cur + x);\n  best = Math.max(best, cur);\n}\nconsole.log(best);\n")),
]

def pairs(i):
    k, *a = map(int, i.split())
    return str(sum(1 for x in range(len(a)) for y in range(x + 1, len(a)) if a[x] + a[y] == k))

def bsearch(i):
    t, *a = map(int, i.split())
    return str(a.index(t)) if t in a else "-1"

def longest_pal(s):
    best = 0
    for x in range(len(s)):
        for y in range(x, len(s)):
            if s[x:y + 1] == s[x:y + 1][::-1]: best = max(best, y - x + 1)
    return str(best)

def coins(i):
    amount, *cs = map(int, i.split())
    inf = float("inf")
    best = [0] + [inf] * amount
    for v in range(1, amount + 1):
        for c_ in cs:
            if c_ <= v: best[v] = min(best[v], best[v - c_] + 1)
    return str(best[amount] if best[amount] != inf else -1)

def lis(i):
    a = list(map(int, i.split()))
    best = [1] * len(a)
    for x in range(len(a)):
        for y in range(x):
            if a[y] < a[x]: best[x] = max(best[x], best[y] + 1)
    return str(max(best))

def queens(i):
    n = int(i)
    def place(row, cols, d1, d2):
        if row == n: return 1
        return sum(place(row + 1, cols | {k}, d1 | {row + k}, d2 | {row - k})
                   for k in range(n) if k not in cols and row + k not in d1 and row - k not in d2)
    return str(place(0, frozenset(), frozenset(), frozenset()))

def modpow(i):
    a, b, m = map(int, i.split())
    return str(pow(a, b, m))

READ_ALL = "\tvar a []int\n\tfor {\n\t\tvar x int\n\t\tif _, err := fmt.Scan(&x); err != nil {\n\t\t\tbreak\n\t\t}\n\t\ta = append(a, x)\n\t}\n"

CH += [
 c("two-sum-pairs", "Pairs with a Given Sum", "intermediate", "Hash maps", 40,
   "Count the pairs of positions i < j whose numbers add up to k.", "One line: the target k, then 1 to 1000 integers, all separated by spaces.", "The number of pairs.",
   ["Checking every pair works but is slow for big lists.", "Remember how many times each number has appeared so far. For each new x, add the count of k - x."], pairs,
   ["5 1 4 2 3", "6 3 3 3", "0 1 -1 2 -2 0 0", "10 5", "7 1 2 3 4 5 6 7 8"],
   sols(GO("\tvar k, x, count int\n\tfmt.Scan(&k)\n\tseen := map[int]int{}\n\tfor {\n\t\tif _, err := fmt.Scan(&x); err != nil {\n\t\t\tbreak\n\t\t}\n\t\tcount += seen[k-x]\n\t\tseen[x]++\n\t}\n\tfmt.Println(count)"),
        "k, *a = map(int, input().split())\nseen = {}\ncount = 0\nfor x in a:\n    count += seen.get(k - x, 0)\n    seen[x] = seen.get(x, 0) + 1\nprint(count)\n",
        "const [k, ...a] = input.split(' ').map(Number);\nconst seen = new Map();\nlet count = 0;\nfor (const x of a) {\n  count += seen.get(k - x) ?? 0;\n  seen.set(x, (seen.get(x) ?? 0) + 1);\n}\nconsole.log(count);\n",
        "const [k, ...a] = input.split(' ').map(Number);\nconst seen = new Map<number, number>();\nlet count = 0;\nfor (const x of a) {\n  count += seen.get(k - x) ?? 0;\n  seen.set(x, (seen.get(x) ?? 0) + 1);\n}\nconsole.log(count);\n")),
 c("binary-search", "Binary Search", "intermediate", "Searching", 45,
   "Find the position of a target in a sorted list. Positions start at 0. Print -1 if the target is not there. All numbers in the list are different.",
   "One line: the target, then 1 to 1000 integers in increasing order, separated by spaces.", "The position of the target, or -1.",
   ["Look at the middle item. If it is too small, the target can only be to its right; if too big, to its left.", "Keep two ends, lo and hi, and move one of them each round."], bsearch,
   ["7 1 3 5 7 9", "4 1 3 5 7 9", "1 1", "2 1", "-3 -10 -3 0 5", "100 1 2 3 4 5 6 7 8 9 10 11 12 100"],
   sols(GO(READ_ALL.replace("\tvar a []int\n", "\tvar t int\n\tfmt.Scan(&t)\n\tvar a []int\n") + "\tlo, hi := 0, len(a)-1\n\tfor lo <= hi {\n\t\tmid := (lo + hi) / 2\n\t\tswitch {\n\t\tcase a[mid] == t:\n\t\t\tfmt.Println(mid)\n\t\t\treturn\n\t\tcase a[mid] < t:\n\t\t\tlo = mid + 1\n\t\tdefault:\n\t\t\thi = mid - 1\n\t\t}\n\t}\n\tfmt.Println(-1)"),
        "t, *a = map(int, input().split())\nlo, hi = 0, len(a) - 1\nwhile lo <= hi:\n    mid = (lo + hi) // 2\n    if a[mid] == t:\n        print(mid)\n        break\n    if a[mid] < t:\n        lo = mid + 1\n    else:\n        hi = mid - 1\nelse:\n    print(-1)\n",
        "const [t, ...a] = input.split(' ').map(Number);\nlet lo = 0, hi = a.length - 1, found = -1;\nwhile (lo <= hi) {\n  const mid = Math.floor((lo + hi) / 2);\n  if (a[mid] === t) { found = mid; break; }\n  if (a[mid] < t) lo = mid + 1;\n  else hi = mid - 1;\n}\nconsole.log(found);\n")),
 c("longest-palindrome", "Longest Palindrome Inside", "advanced", "Strings", 60,
   "Find the length of the longest palindromic piece (substring) of a word. A palindrome reads the same forwards and backwards.",
   "One line of 1 to 1000 lower-case letters.", "The length of the longest palindromic substring.",
   ["Every palindrome has a centre: one letter, or the gap between two letters.", "From each centre, grow outwards while the two ends match."], longest_pal,
   ["babad", "cbbd", "a", "forgeeksskeegfor", "abcde", "aaaa"],
   sols(GO(READ + "\tbest := 0\n\texpand := func(l, r int) {\n\t\tfor l >= 0 && r < len(s) && s[l] == s[r] {\n\t\t\tl--\n\t\t\tr++\n\t\t}\n\t\tif r-l-1 > best {\n\t\t\tbest = r - l - 1\n\t\t}\n\t}\n\tfor i := range s {\n\t\texpand(i, i)\n\t\texpand(i, i+1)\n\t}\n\tfmt.Println(best)", GOLINE),
        "s = input()\nbest = 0\nfor i in range(len(s)):\n    for l, r in ((i, i), (i, i + 1)):\n        while l >= 0 and r < len(s) and s[l] == s[r]:\n            l -= 1\n            r += 1\n        best = max(best, r - l - 1)\nprint(best)\n",
        "const s = input;\nlet best = 0;\nfor (let i = 0; i < s.length; i++) {\n  for (const [a, b] of [[i, i], [i, i + 1]]) {\n    let l = a, r = b;\n    while (l >= 0 && r < s.length && s[l] === s[r]) { l--; r++; }\n    best = Math.max(best, r - l - 1);\n  }\n}\nconsole.log(best);\n")),
 c("grid-paths", "Paths Through a Grid", "intermediate", "Dynamic programming", 45,
   "A robot starts in the top-left cell of a grid and may only move right or down. Count the different paths to the bottom-right cell.",
   "One line with two integers: rows r and columns c, 1 ≤ r, c ≤ 15.", "The number of paths.",
   ["Every cell in the first row or column can be reached in exactly one way.", "Any other cell can be reached from the cell above or the cell to its left: add their counts."], lambda i: str(__import__("math").comb(sum(map(int, i.split())) - 2, int(i.split()[0]) - 1)),
   ["3 3", "1 1", "2 2", "7 3", "15 15", "1 10"],
   sols(GO("\tvar r, c int\n\tfmt.Scan(&r, &c)\n\tdp := make([][]int, r)\n\tfor i := range dp {\n\t\tdp[i] = make([]int, c)\n\t\tfor j := range dp[i] {\n\t\t\tif i == 0 || j == 0 {\n\t\t\t\tdp[i][j] = 1\n\t\t\t} else {\n\t\t\t\tdp[i][j] = dp[i-1][j] + dp[i][j-1]\n\t\t\t}\n\t\t}\n\t}\n\tfmt.Println(dp[r-1][c-1])"),
        "r, c = map(int, input().split())\ndp = [[1] * c for _ in range(r)]\nfor i in range(1, r):\n    for j in range(1, c):\n        dp[i][j] = dp[i - 1][j] + dp[i][j - 1]\nprint(dp[r - 1][c - 1])\n",
        "const [r, c] = input.split(' ').map(Number);\nconst dp = Array.from({ length: r }, () => new Array(c).fill(1));\nfor (let i = 1; i < r; i++) {\n  for (let j = 1; j < c; j++) dp[i][j] = dp[i - 1][j] + dp[i][j - 1];\n}\nconsole.log(dp[r - 1][c - 1]);\n",
        "const [r, c] = input.split(' ').map(Number);\nconst dp: number[][] = Array.from({ length: r }, () => new Array<number>(c).fill(1));\nfor (let i = 1; i < r; i++) {\n  for (let j = 1; j < c; j++) dp[i][j] = dp[i - 1][j] + dp[i][j - 1];\n}\nconsole.log(dp[r - 1][c - 1]);\n")),
 c("coin-change", "Fewest Coins", "advanced", "Dynamic programming", 70,
   "Given coin values (you may use each as often as you like), find the fewest coins that add up to an amount. Print -1 if it is impossible.",
   "One line: the amount (0 to 10000), then 1 to 10 coin values, separated by spaces.", "The fewest coins, or -1.",
   ["Work out the answer for amount 1, then 2, then 3, and so on.", "The best answer for amount v is one coin more than the best answer for v - coin, for the best choice of coin."], coins,
   ["11 1 2 5", "3 2", "0 1", "7 2 4", "100 1 5 10 25", "27 9 6 5 1"],
   sols(GO(READ_ALL.replace("\tvar a []int\n", "\tvar amount int\n\tfmt.Scan(&amount)\n\tvar a []int\n") + "\tbest := make([]int, amount+1)\n\tfor v := 1; v <= amount; v++ {\n\t\tbest[v] = -1\n\t\tfor _, c := range a {\n\t\t\tif c <= v && best[v-c] >= 0 && (best[v] < 0 || best[v-c]+1 < best[v]) {\n\t\t\t\tbest[v] = best[v-c] + 1\n\t\t\t}\n\t\t}\n\t}\n\tfmt.Println(best[amount])"),
        "amount, *coins = map(int, input().split())\ninf = float('inf')\nbest = [0] + [inf] * amount\nfor v in range(1, amount + 1):\n    for c in coins:\n        if c <= v:\n            best[v] = min(best[v], best[v - c] + 1)\nprint(best[amount] if best[amount] != inf else -1)\n",
        "const [amount, ...coins] = input.split(' ').map(Number);\nconst best = [0];\nfor (let v = 1; v <= amount; v++) {\n  best[v] = Infinity;\n  for (const c of coins) {\n    if (c <= v) best[v] = Math.min(best[v], best[v - c] + 1);\n  }\n}\nconsole.log(best[amount] === Infinity ? -1 : best[amount]);\n")),
 c("longest-increasing-subsequence", "Longest Increasing Run", "advanced", "Dynamic programming", 70,
   "Find the length of the longest strictly increasing subsequence of a list. A subsequence keeps the original order but may skip numbers.",
   "One line of 1 to 1000 integers separated by spaces.", "The length of the longest strictly increasing subsequence.",
   ["For each position, store the longest increasing subsequence that ends there.", "Look back at every earlier smaller number and extend its best by one."], lis,
   ["10 9 2 5 3 7 101 18", "5", "5 4 3 2 1", "1 2 3 4 5", "0 8 4 12 2 10 6 14 1 9 5 13 3 11 7 15", "3 3 3"],
   sols(GO(READ_ALL + "\tbest := make([]int, len(a))\n\tres := 0\n\tfor i := range a {\n\t\tbest[i] = 1\n\t\tfor j := 0; j < i; j++ {\n\t\t\tif a[j] < a[i] {\n\t\t\t\tbest[i] = max(best[i], best[j]+1)\n\t\t\t}\n\t\t}\n\t\tres = max(res, best[i])\n\t}\n\tfmt.Println(res)"),
        "a = list(map(int, input().split()))\nbest = [1] * len(a)\nfor i in range(len(a)):\n    for j in range(i):\n        if a[j] < a[i]:\n            best[i] = max(best[i], best[j] + 1)\nprint(max(best))\n",
        "const a = input.split(' ').map(Number);\nconst best = a.map(() => 1);\nfor (let i = 0; i < a.length; i++) {\n  for (let j = 0; j < i; j++) {\n    if (a[j] < a[i]) best[i] = Math.max(best[i], best[j] + 1);\n  }\n}\nconsole.log(Math.max(...best));\n")),
 c("count-queens", "Count the Queens", "advanced", "Backtracking", 80,
   "In how many ways can n queens be placed on an n × n chess board so that no two queens attack each other (no shared row, column or diagonal)?",
   "One integer n, 1 ≤ n ≤ 8.", "The number of arrangements.",
   ["Place one queen per row, trying each column in turn.", "Keep track of used columns and diagonals. When a row has no safe column, step back and try the next option (backtracking)."], queens,
   ["4", "1", "6", "8", "5", "3"],
   sols(GO("\tvar n int\n\tfmt.Scan(&n)\n\tcols := make([]bool, n)\n\td1 := make([]bool, 2*n)\n\td2 := make([]bool, 2*n)\n\tcount := 0\n\tvar place func(row int)\n\tplace = func(row int) {\n\t\tif row == n {\n\t\t\tcount++\n\t\t\treturn\n\t\t}\n\t\tfor c := 0; c < n; c++ {\n\t\t\tif cols[c] || d1[row+c] || d2[row-c+n] {\n\t\t\t\tcontinue\n\t\t\t}\n\t\t\tcols[c], d1[row+c], d2[row-c+n] = true, true, true\n\t\t\tplace(row + 1)\n\t\t\tcols[c], d1[row+c], d2[row-c+n] = false, false, false\n\t\t}\n\t}\n\tplace(0)\n\tfmt.Println(count)"),
        "n = int(input())\ncols, d1, d2 = set(), set(), set()\n\n\ndef place(row):\n    if row == n:\n        return 1\n    total = 0\n    for c in range(n):\n        if c in cols or row + c in d1 or row - c in d2:\n            continue\n        cols.add(c)\n        d1.add(row + c)\n        d2.add(row - c)\n        total += place(row + 1)\n        cols.remove(c)\n        d1.remove(row + c)\n        d2.remove(row - c)\n    return total\n\n\nprint(place(0))\n",
        "const n = Number(input);\nconst cols = new Set(), d1 = new Set(), d2 = new Set();\n\nfunction place(row) {\n  if (row === n) return 1;\n  let total = 0;\n  for (let c = 0; c < n; c++) {\n    if (cols.has(c) || d1.has(row + c) || d2.has(row - c)) continue;\n    cols.add(c); d1.add(row + c); d2.add(row - c);\n    total += place(row + 1);\n    cols.delete(c); d1.delete(row + c); d2.delete(row - c);\n  }\n  return total;\n}\n\nconsole.log(place(0));\n",
        "const n = Number(input);\nconst cols = new Set<number>(), d1 = new Set<number>(), d2 = new Set<number>();\n\nfunction place(row: number): number {\n  if (row === n) return 1;\n  let total = 0;\n  for (let c = 0; c < n; c++) {\n    if (cols.has(c) || d1.has(row + c) || d2.has(row - c)) continue;\n    cols.add(c); d1.add(row + c); d2.add(row - c);\n    total += place(row + 1);\n    cols.delete(c); d1.delete(row + c); d2.delete(row - c);\n  }\n  return total;\n}\n\nconsole.log(place(0));\n")),
 c("mod-pow", "Fast Power with a Remainder", "advanced", "Number theory", 70,
   "Compute a to the power b, then take the remainder when dividing by m. The power itself is far too big to write down, so keep every step small.",
   "One line with three integers a, b and m: 0 ≤ a ≤ 1,000,000,000, 0 ≤ b ≤ 1,000,000,000, 1 ≤ m ≤ 1,000,000,007.", "(a to the power b) mod m.",
   ["Take the remainder after every multiplication.", "Square the base and halve b each round (exponentiation by squaring): about 30 rounds instead of a billion."], modpow,
   ["2 10 1000", "3 0 7", "5 3 1", "7 100 13", "123456789 987654321 1000000007", "10 9 6"],
   sols(GO("\tvar a, b, m int\n\tfmt.Scan(&a, &b, &m)\n\tresult, base := 1%m, a%m\n\tfor b > 0 {\n\t\tif b%2 == 1 {\n\t\t\tresult = result * base % m\n\t\t}\n\t\tbase = base * base % m\n\t\tb /= 2\n\t}\n\tfmt.Println(result)"),
        "a, b, m = map(int, input().split())\nresult, base = 1 % m, a % m\nwhile b > 0:\n    if b % 2 == 1:\n        result = result * base % m\n    base = base * base % m\n    b //= 2\nprint(result)\n",
        "const [a, b, m] = input.split(' ').map(BigInt);\nlet result = 1n % m, base = a % m, e = b;\nwhile (e > 0n) {\n  if (e % 2n === 1n) result = result * base % m;\n  base = base * base % m;\n  e /= 2n;\n}\nconsole.log(result.toString());\n")),
]

out = pathlib.Path(__file__).parent.parent / "database/seeds/challenges.json"
out.write_text(json.dumps(CH, indent=1, ensure_ascii=False) + "\n")
print(len(CH), "challenges")
