"""Advanced courses: 8 lessons in each of the four languages. Same structure as
intermediate.py. Every example's output is verified in the sandbox by TestLessonExamples."""

LANGS = ["go", "python", "javascript", "typescript"]
NAMES = {"go": "Go", "python": "Python", "javascript": "JavaScript", "typescript": "TypeScript"}
SUMMARY = {
    "go": "Efficiency, binary search, dynamic programming, backtracking and modular arithmetic in Go.",
    "python": "Efficiency, binary search, dynamic programming, backtracking and modular arithmetic in Python.",
    "javascript": "Efficiency, binary search, dynamic programming, backtracking and modular arithmetic in JavaScript.",
    "typescript": "Efficiency, binary search, dynamic programming, backtracking and modular arithmetic, fully typed.",
}


def build(L, q, go):
    def ex(g, p, j, t=None):
        return {"go": g, "python": p, "javascript": j, "typescript": t if t is not None else j}

    def lesson(slug, module, title, text, notes, examples, output, quiz, challenge, more=()):
        return dict(slug=slug, module=module, title=title, text=text, notes=notes, examples=examples,
                    output=output, quiz=quiz, challenge=challenge, more=list(more))

    LESSONS = [
        lesson("complexity", "Efficiency", "Counting the work: how fast does it grow?",
               "A program that is fine for 10 items can be hopeless for a million. To judge a solution, count how much work it does as the input grows.\n\n"
               "Checking every pair in a list of n items makes about n x n / 2 comparisons: twice as many items means about four times the work. Remembering what you have already seen in a map or set lets you handle each item with one quick lookup, so the work grows in step with the list. Programmers write these growth rates as O(n squared) and O(n).\n\n"
               "The price is memory: the map has to store the numbers it has seen. Trading memory for speed is one of the most common ideas in programming.",
               {"go": "In Go, a `map[int]bool` makes a good set: `seen[x] = true` records a value and `seen[k-x]` reads `false` when it is missing.",
                "python": "In Python, a `set()` answers `x in seen` in one quick step, however large it is.",
                "javascript": "In JavaScript, `new Set()` has `has` and `add`, and both are quick however large the set is.",
                "typescript": "In TypeScript, `new Set<number>()` tells the compiler what the set holds."},
               ex(go('\tk := 21\n\tnums := make([]int, 20)\n\tfor i := range nums {\n\t\tnums[i] = i + 1\n\t}\n\tslow := 0\n\tfor i := 0; i < len(nums); i++ {\n\t\tfor j := i + 1; j < len(nums); j++ {\n\t\t\tslow++ // one comparison\n\t\t}\n\t}\n\tseen := map[int]bool{}\n\tfast, pairs := 0, 0\n\tfor _, x := range nums {\n\t\tfast++\n\t\tif seen[k-x] {\n\t\t\tpairs++\n\t\t}\n\t\tseen[x] = true\n\t}\n\tfmt.Println(pairs, slow, fast)\n'),
                  'k = 21\nnums = list(range(1, 21))\nslow = 0\nfor i in range(len(nums)):\n    for j in range(i + 1, len(nums)):\n        slow += 1  # one comparison\nseen = set()\nfast = 0\npairs = 0\nfor x in nums:\n    fast += 1\n    if k - x in seen:\n        pairs += 1\n    seen.add(x)\nprint(pairs, slow, fast)\n',
                  'const k = 21;\nconst nums = Array.from({ length: 20 }, (_, i) => i + 1);\nlet slow = 0;\nfor (let i = 0; i < nums.length; i++) {\n  for (let j = i + 1; j < nums.length; j++) {\n    slow++; // one comparison\n  }\n}\nconst seen = new Set();\nlet fast = 0, pairs = 0;\nfor (const x of nums) {\n  fast++;\n  if (seen.has(k - x)) pairs++;\n  seen.add(x);\n}\nconsole.log(pairs, slow, fast);\n',
                  'const k = 21;\nconst nums: number[] = Array.from({ length: 20 }, (_, i) => i + 1);\nlet slow = 0;\nfor (let i = 0; i < nums.length; i++) {\n  for (let j = i + 1; j < nums.length; j++) {\n    slow++; // one comparison\n  }\n}\nconst seen = new Set<number>();\nlet fast = 0, pairs = 0;\nfor (const x of nums) {\n  fast++;\n  if (seen.has(k - x)) pairs++;\n  seen.add(x);\n}\nconsole.log(pairs, slow, fast);\n'),
               "10 190 20\n",
               [q("If a list grows from 1,000 to 2,000 items, how does the work of a check-every-pair loop change?", "It grows about four times", ["It doubles", "It stays the same"], "Pairs grow with n times n, so doubling n quadruples the work."),
                q("How does the set-based version get faster?", "It remembers earlier numbers, so each new number needs one quick lookup", ["It skips half of the list", "It sorts the list first"], "One lookup per item means the work grows in step with the list.")],
               "two-sum-pairs"),
        lesson("binary-search", "Efficiency", "Binary search: halve the problem",
               "To find a name in a phone book you do not read every page. You open it in the middle, see whether your name comes before or after, and throw away half the book. Repeat, and you find any name in a handful of steps.\n\n"
               "**Binary search** does exactly this on a **sorted** list. Keep two ends, `lo` and `hi`. Look at the middle item: if it is the target you are done, if it is too small move `lo` past it, if it is too big move `hi` before it. Each round halves what is left, so a million items need only about 20 steps.\n\n"
               "The list must be sorted. On an unsorted list, binary search gives wrong answers without any warning.".replace("**", ""),
               {"go": "In Go, `(lo + hi) / 2` is whole-number division, which is what you want for a middle index. The standard library has `sort.SearchInts`, but writing the loop yourself is the best way to learn it.",
                "python": "In Python, use `//` for whole-number division: `mid = (lo + hi) // 2`. The standard library has a `bisect` module, but writing the loop yourself is the best way to learn it.",
                "javascript": "In JavaScript, `/` gives decimals, so round down with `Math.floor((lo + hi) / 2)` to get a valid index.",
                "typescript": "In TypeScript, `/` gives a `number` that may have decimals, so round down with `Math.floor((lo + hi) / 2)` to get a valid index."},
               ex(go('\tnums := make([]int, 15)\n\tfor i := range nums {\n\t\tnums[i] = 2*i + 1\n\t}\n\tlo, hi, steps, found := 0, len(nums)-1, 0, -1\n\tfor lo <= hi {\n\t\tsteps++\n\t\tmid := (lo + hi) / 2\n\t\tif nums[mid] == 23 {\n\t\t\tfound = mid\n\t\t\tbreak\n\t\t}\n\t\tif nums[mid] < 23 {\n\t\t\tlo = mid + 1\n\t\t} else {\n\t\t\thi = mid - 1\n\t\t}\n\t}\n\tfmt.Println(found, steps)\n'),
                  'nums = list(range(1, 30, 2))\nlo, hi = 0, len(nums) - 1\nsteps = 0\nfound = -1\nwhile lo <= hi:\n    steps += 1\n    mid = (lo + hi) // 2\n    if nums[mid] == 23:\n        found = mid\n        break\n    if nums[mid] < 23:\n        lo = mid + 1\n    else:\n        hi = mid - 1\nprint(found, steps)\n',
                  'const nums = Array.from({ length: 15 }, (_, i) => 2 * i + 1);\nlet lo = 0, hi = nums.length - 1, steps = 0, found = -1;\nwhile (lo <= hi) {\n  steps++;\n  const mid = Math.floor((lo + hi) / 2);\n  if (nums[mid] === 23) {\n    found = mid;\n    break;\n  }\n  if (nums[mid] < 23) lo = mid + 1;\n  else hi = mid - 1;\n}\nconsole.log(found, steps);\n'),
               "11 2\n",
               [q("What must be true about the list for binary search to work?", "It must be sorted", ["It must have an even length", "It must contain no negative numbers"], "Throwing away half the list is only safe when the order tells you which half."),
                q("About how many steps does binary search need for 1,000,000 sorted items?", "About 20", ["About 1,000", "About 500,000"], "Halving a million twenty times reaches 1.")],
               "binary-search", ["sort-numbers"]),
        lesson("expand-centre", "Efficiency", "Smarter than brute force: expanding from a centre",
               "A **palindrome** reads the same forwards and backwards. To find the longest palindromic piece inside a word, the brute-force way tests every substring, which is a lot of work.\n\n"
               "Notice that every palindrome has a **centre**: one letter in the middle (as in `aba`) or the gap between two letters (as in `abba`). From each possible centre, grow outwards one letter on each side for as long as the two letters match. A word of n letters has about 2n centres, and each grows at most n steps, so the work is far smaller than testing every substring.".replace("**", ""),
               {"go": "In Go, a small function value such as `expand := func(l, r int) { ... }` can change the outer variable `best` directly, so you do not need to return anything.",
                "python": "In Python, loop over the two kinds of centre with `for l, r in ((i, i), (i, i + 1))`, and update `best` with `max`.",
                "javascript": "In JavaScript, loop over both kinds of centre with `for (const [a, b] of [[i, i], [i, i + 1]])`, and update `best` with `Math.max`.",
                "typescript": "In TypeScript, `for (const [a, b] of [[i, i], [i, i + 1]])` works because the compiler knows each pair holds two numbers."},
               ex(go('\ts := "babad"\n\tbest := 0\n\texpand := func(l, r int) {\n\t\tfor l >= 0 && r < len(s) && s[l] == s[r] {\n\t\t\tl--\n\t\t\tr++\n\t\t}\n\t\tif r-l-1 > best {\n\t\t\tbest = r - l - 1\n\t\t}\n\t}\n\tfor i := range s {\n\t\texpand(i, i)\n\t\texpand(i, i+1)\n\t}\n\tfmt.Println(best)\n'),
                  's = "babad"\nbest = 0\nfor i in range(len(s)):\n    for l, r in ((i, i), (i, i + 1)):\n        while l >= 0 and r < len(s) and s[l] == s[r]:\n            l -= 1\n            r += 1\n        best = max(best, r - l - 1)\nprint(best)\n',
                  'const s = "babad";\nlet best = 0;\nfor (let i = 0; i < s.length; i++) {\n  for (const [a, b] of [[i, i], [i, i + 1]]) {\n    let l = a, r = b;\n    while (l >= 0 && r < s.length && s[l] === s[r]) {\n      l--;\n      r++;\n    }\n    best = Math.max(best, r - l - 1);\n  }\n}\nconsole.log(best);\n'),
               "3\n",
               [q("What is the centre of an even-length palindrome such as \"abba\"?", "The gap between the two middle letters", ["The first letter", "There is no centre"], "The two b's mirror each other around the gap between them."),
                q("Why is expanding from centres faster than checking every substring?", "Each centre grows only while the letters keep matching", ["It skips the last letter", "It works on a sorted copy of the word"], "A centre stops as soon as the two ends differ.")],
               "longest-palindrome", ["palindrome"]),
        lesson("memoisation", "Dynamic programming", "Never solve the same problem twice",
               "Some problems break into smaller versions of themselves, and those smaller versions repeat. Counting the paths through a grid is one: the number of ways to reach a cell is the number of ways to reach the cell above it plus the number of ways to reach the cell to its left.\n\n"
               "A plain recursive solution answers the same question again and again and gets very slow. **Memoisation** fixes that with a cache: before computing an answer, check whether you already have it. If so, return it. If not, compute it once and store it. This is the first idea of dynamic programming.\n\n"
               "With a cache, the work is just the number of different questions, here rows times columns.".replace("**", ""),
               {"go": "In Go, an array such as `[2]int` can be a map key, so `memo[[2]int{r, c}]` stores one answer per cell. A recursive function that calls itself must be declared first with `var paths func(r, c int) int`.",
                "python": "In Python, a tuple such as `(r, c)` can be a dictionary key. The standard library can do this caching for you with `functools.cache`, but doing it by hand shows what happens.",
                "javascript": "In JavaScript, a `Map` needs a single key, so join the row and column into text such as `` `${r},${c}` ``. `memo.get(key)` is `undefined` when nothing is stored yet.",
                "typescript": "In TypeScript, declare the cache as `new Map<string, number>()`. `memo.get(key)` has the type `number | undefined`, and the compiler makes you handle the missing case."},
               ex(go('\tmemo := map[[2]int]int{}\n\tvar paths func(r, c int) int\n\tpaths = func(r, c int) int {\n\t\tif r == 0 || c == 0 {\n\t\t\treturn 1\n\t\t}\n\t\tkey := [2]int{r, c}\n\t\tif v, ok := memo[key]; ok {\n\t\t\treturn v\n\t\t}\n\t\tmemo[key] = paths(r-1, c) + paths(r, c-1)\n\t\treturn memo[key]\n\t}\n\tfmt.Println(paths(5, 5), len(memo))\n'),
                  'memo = {}\n\n\ndef paths(r, c):\n    if r == 0 or c == 0:\n        return 1\n    if (r, c) not in memo:\n        memo[(r, c)] = paths(r - 1, c) + paths(r, c - 1)\n    return memo[(r, c)]\n\n\nprint(paths(5, 5), len(memo))\n',
                  'const memo = new Map();\n\nfunction paths(r, c) {\n  if (r === 0 || c === 0) return 1;\n  const key = `${r},${c}`;\n  const hit = memo.get(key);\n  if (hit !== undefined) return hit;\n  const value = paths(r - 1, c) + paths(r, c - 1);\n  memo.set(key, value);\n  return value;\n}\n\nconsole.log(paths(5, 5), memo.size);\n',
                  'const memo = new Map<string, number>();\n\nfunction paths(r: number, c: number): number {\n  if (r === 0 || c === 0) return 1;\n  const key = `${r},${c}`;\n  const hit = memo.get(key);\n  if (hit !== undefined) return hit;\n  const value = paths(r - 1, c) + paths(r, c - 1);\n  memo.set(key, value);\n  return value;\n}\n\nconsole.log(paths(5, 5), memo.size);\n'),
               "252 25\n",
               [q("What does memoisation do?", "It stores each answer so it is computed only once", ["It sorts the answers", "It makes the program use less memory"], "The cache trades a little memory for a lot of saved work."),
                q("Why does the cached version stay fast on a bigger grid?", "There are only rows times columns different questions to answer", ["Bigger grids have fewer paths", "The cache is cleared on every call"], "Each cell is worked out once, however many paths run through it.")],
               "grid-paths"),
        lesson("dp-coins", "Dynamic programming", "Building a table of answers",
               "Memoisation works from the big question down. You can also work from the small questions **up**, filling a table in order so that every answer you need is already there. This is the other classic form of dynamic programming.\n\n"
               "Take the fewest coins that make an amount. The table `best[v]` holds the fewest coins for exactly `v`. It starts with `best[0] = 0`, because zero coins make zero. For every larger `v`, try each coin `c` that fits: the answer could be one coin more than `best[v - c]`. Keep the smallest, and remember that some amounts are impossible.".replace("**", ""),
               {"go": "In Go, use `-1` to mean \"impossible\" and check `best[v-c] >= 0` before using it. A slice made with `make([]int, amount+1)` starts filled with zeros.",
                "python": "In Python, `float('inf')` is a handy stand-in for \"impossible so far\", because `min` ignores it whenever a real answer exists.",
                "javascript": "In JavaScript, `Infinity` is a handy stand-in for \"impossible so far\", because `Math.min` ignores it whenever a real answer exists.",
                "typescript": "In TypeScript, `Infinity` is a valid `number`, so a `number[]` table can hold \"impossible so far\" without any special type."},
               ex(go('\tfmt.Println(fewest(11, []int{1, 2, 5}), fewest(3, []int{2}))\n',
                     top='func fewest(amount int, coins []int) int {\n\tbest := make([]int, amount+1)\n\tfor v := 1; v <= amount; v++ {\n\t\tbest[v] = -1\n\t\tfor _, c := range coins {\n\t\t\tif c <= v && best[v-c] >= 0 && (best[v] < 0 || best[v-c]+1 < best[v]) {\n\t\t\t\tbest[v] = best[v-c] + 1\n\t\t\t}\n\t\t}\n\t}\n\treturn best[amount]\n}\n\n'),
                  'def fewest(amount, coins):\n    inf = float("inf")\n    best = [0] + [inf] * amount\n    for v in range(1, amount + 1):\n        for c in coins:\n            if c <= v:\n                best[v] = min(best[v], best[v - c] + 1)\n    return best[amount] if best[amount] != inf else -1\n\n\nprint(fewest(11, [1, 2, 5]), fewest(3, [2]))\n',
                  'function fewest(amount, coins) {\n  const best = [0];\n  for (let v = 1; v <= amount; v++) {\n    best[v] = Infinity;\n    for (const c of coins) {\n      if (c <= v) best[v] = Math.min(best[v], best[v - c] + 1);\n    }\n  }\n  return best[amount] === Infinity ? -1 : best[amount];\n}\n\nconsole.log(fewest(11, [1, 2, 5]), fewest(3, [2]));\n',
                  'function fewest(amount: number, coins: number[]): number {\n  const best: number[] = [0];\n  for (let v = 1; v <= amount; v++) {\n    best[v] = Infinity;\n    for (const c of coins) {\n      if (c <= v) best[v] = Math.min(best[v], best[v - c] + 1);\n    }\n  }\n  return best[amount] === Infinity ? -1 : best[amount];\n}\n\nconsole.log(fewest(11, [1, 2, 5]), fewest(3, [2]));\n'),
               "3 -1\n",
               [q("In the coin table, what does best[v] mean?", "The fewest coins that make exactly v", ["The largest coin that fits into v", "The number of ways to make v"], "Every entry answers the same question for a different amount."),
                q("Why does the table start with best[0] = 0?", "Zero coins make zero, and every other answer is built on top of it", ["Arrays always start at zero", "It marks the largest coin"], "Each answer is one coin plus an earlier answer, so the chain must start somewhere.")],
               "coin-change"),
        lesson("dp-sequences", "Dynamic programming", "Dynamic programming on sequences",
               "Dynamic programming also works on lists. Take the **longest increasing subsequence**: the longest group of numbers, in their original order but with gaps allowed, that keeps going up.\n\n"
               "Let `best[i]` be the length of the longest increasing subsequence that **ends at position i**. Position `i` can extend any earlier position `j` whose number is smaller, so `best[i]` is one more than the best of those, or 1 if there are none. The answer to the whole problem is the largest value in the table.\n\n"
               "Choosing the right meaning for the table, here \"ends at i\", is most of the skill.".replace("**", ""),
               {"go": "In Go 1.21 and later, `max` is built in, so `best[i] = max(best[i], best[j]+1)` works directly. `strings.Trim(fmt.Sprint(best), \"[]\")` prints a slice without its brackets.",
                "python": "In Python, `print(*best)` prints the items separated by spaces, and `max(best)` is the answer.",
                "javascript": "In JavaScript, `a.map(() => 1)` creates a table of ones the same length as `a`, and `Math.max(...best)` is the answer.",
                "typescript": "In TypeScript, `a.map(() => 1)` is a `number[]` of ones, and `Math.max(...best)` is the answer."},
               ex(go('\ta := []int{10, 9, 2, 5, 3, 7, 101, 18}\n\tbest := make([]int, len(a))\n\tres := 0\n\tfor i := range a {\n\t\tbest[i] = 1\n\t\tfor j := 0; j < i; j++ {\n\t\t\tif a[j] < a[i] {\n\t\t\t\tbest[i] = max(best[i], best[j]+1)\n\t\t\t}\n\t\t}\n\t\tres = max(res, best[i])\n\t}\n\tfmt.Println(strings.Trim(fmt.Sprint(best), "[]"), "|", res)\n', '(\n\t"fmt"\n\t"strings"\n)'),
                  'a = [10, 9, 2, 5, 3, 7, 101, 18]\nbest = [1] * len(a)\nfor i in range(len(a)):\n    for j in range(i):\n        if a[j] < a[i]:\n            best[i] = max(best[i], best[j] + 1)\nprint(*best, "|", max(best))\n',
                  'const a = [10, 9, 2, 5, 3, 7, 101, 18];\nconst best = a.map(() => 1);\nfor (let i = 0; i < a.length; i++) {\n  for (let j = 0; j < i; j++) {\n    if (a[j] < a[i]) best[i] = Math.max(best[i], best[j] + 1);\n  }\n}\nconsole.log(best.join(" "), "|", Math.max(...best));\n'),
               "1 1 1 2 2 3 4 4 | 4\n",
               [q("What does best[i] store in this table?", "The length of the longest increasing subsequence that ends at position i", ["The largest number up to position i", "How many numbers are smaller than a[i]"], "Fixing where the subsequence ends makes each answer depend only on earlier answers."),
                q("How is best[i] worked out?", "One more than the best earlier result among smaller numbers", ["The sum of all earlier results", "The average of the earlier results"], "Position i extends the best subsequence that ends in a smaller number.")],
               "longest-increasing-subsequence"),
        lesson("backtracking", "Search and numbers", "Backtracking: try, check, undo",
               "Some problems ask you to choose from many options, where most combinations are wrong. **Backtracking** builds an answer one choice at a time. After each choice it checks whether the answer can still work. If it can, it goes deeper. If it cannot, it **undoes** the last choice and tries the next option.\n\n"
               "Counting the subsets of a list that add up to a target is a small example: for each number, either take it or skip it. When the remaining target hits 0 you have found one. If it goes below 0 or the numbers run out, stop early because this branch is hopeless. The queens puzzle works the same way, placing one queen per row and undoing a placement when a row has no safe square.".replace("**", ""),
               {"go": "In Go, a recursive helper stored in a variable must be declared before it is defined: `var count func(i, remaining int) int`, then `count = func(...) int { ... }`.",
                "python": "In Python, a recursive helper is a normal `def` function that calls itself. Python allows about 1000 nested calls, which is plenty for puzzles this size.",
                "javascript": "In JavaScript, a recursive helper is a normal `function` that calls itself. Deep recursion is limited by the call stack, but puzzles this size stay far below the limit.",
                "typescript": "In TypeScript, give the recursive helper explicit types, as in `function count(i: number, remaining: number): number`, so the compiler can check every call."},
               ex(go('\tnums := []int{1, 2, 3, 4}\n\tvar count func(i, remaining int) int\n\tcount = func(i, remaining int) int {\n\t\tif remaining == 0 {\n\t\t\treturn 1\n\t\t}\n\t\tif i == len(nums) || remaining < 0 {\n\t\t\treturn 0\n\t\t}\n\t\treturn count(i+1, remaining-nums[i]) + count(i+1, remaining)\n\t}\n\tfmt.Println(count(0, 5))\n'),
                  'nums = [1, 2, 3, 4]\n\n\ndef count(i, remaining):\n    if remaining == 0:\n        return 1\n    if i == len(nums) or remaining < 0:\n        return 0\n    return count(i + 1, remaining - nums[i]) + count(i + 1, remaining)\n\n\nprint(count(0, 5))\n',
                  'const nums = [1, 2, 3, 4];\n\nfunction count(i, remaining) {\n  if (remaining === 0) return 1;\n  if (i === nums.length || remaining < 0) return 0;\n  return count(i + 1, remaining - nums[i]) + count(i + 1, remaining);\n}\n\nconsole.log(count(0, 5));\n',
                  'const nums: number[] = [1, 2, 3, 4];\n\nfunction count(i: number, remaining: number): number {\n  if (remaining === 0) return 1;\n  if (i === nums.length || remaining < 0) return 0;\n  return count(i + 1, remaining - nums[i]) + count(i + 1, remaining);\n}\n\nconsole.log(count(0, 5));\n'),
               "2\n",
               [q("What does backtracking do when a choice leads nowhere?", "It undoes the choice and tries the next option", ["It stops the whole program", "It starts again from the very beginning"], "Only the last choice is undone, so earlier good choices are kept."),
                q("Why return early when remaining is below 0?", "Going further cannot help, so the branch is abandoned", ["To keep the list sorted", "Negative numbers cannot be stored"], "Cutting off hopeless branches is what makes backtracking faster than trying everything.")],
               "count-queens"),
        lesson("modular", "Search and numbers", "Huge numbers and remainders",
               "Some answers are far too big to write down: `2` to the power `1,000,000,000` has hundreds of millions of digits. Often only the **remainder** after dividing by some `m` is wanted. The key fact is that you can take the remainder at every step and get the same final answer: `(a * b) % m` equals `((a % m) * (b % m)) % m`. Numbers then stay small all the way.\n\n"
               "**Exponentiation by squaring** adds a second trick. To compute `a` to the power `b`, keep a `base` and a `result`. When `b` is odd, multiply `result` by `base`. Then square `base` and halve `b`. A power of a billion needs only about 30 rounds instead of a billion multiplications.".replace("**", ""),
               {"go": "In Go, an `int` is 64 bits. The product of two numbers below about 3 billion fits, but anything larger overflows silently and gives wrong answers, so take the remainder before every multiplication.",
                "python": "In Python, integers never overflow, so `pow(a, b, m)` is built in. Writing the loop yourself shows how it works, and keeps every number small.",
                "javascript": "In JavaScript, normal numbers lose exactness above 9 quadrillion. Use `BigInt` (write `2n`, not `2`) for products that can grow that large, and print with `.toString()`.",
                "typescript": "In TypeScript, use the `bigint` type (write `2n`, not `2`) when products can pass 9 quadrillion, and print with `.toString()`. The compiler stops you mixing `bigint` and `number`."},
               ex(go('\tfmt.Println(modPow(2, 100, 1000), 12345*67890%97)\n',
                     top='func modPow(a, b, m int) int {\n\tresult, base := 1%m, a%m\n\tfor b > 0 {\n\t\tif b%2 == 1 {\n\t\t\tresult = result * base % m\n\t\t}\n\t\tbase = base * base % m\n\t\tb /= 2\n\t}\n\treturn result\n}\n\n'),
                  'def mod_pow(a, b, m):\n    result, base = 1 % m, a % m\n    while b > 0:\n        if b % 2 == 1:\n            result = result * base % m\n        base = base * base % m\n        b //= 2\n    return result\n\n\nprint(mod_pow(2, 100, 1000), 12345 * 67890 % 97)\n',
                  'function modPow(a, b, m) {\n  let result = 1n % m, base = a % m, e = b;\n  while (e > 0n) {\n    if (e % 2n === 1n) result = result * base % m;\n    base = base * base % m;\n    e /= 2n;\n  }\n  return result;\n}\n\nconsole.log(modPow(2n, 100n, 1000n).toString(), (12345 * 67890 % 97).toString());\n',
                  'function modPow(a: bigint, b: bigint, m: bigint): bigint {\n  let result = 1n % m, base = a % m, e = b;\n  while (e > 0n) {\n    if (e % 2n === 1n) result = result * base % m;\n    base = base * base % m;\n    e /= 2n;\n  }\n  return result;\n}\n\nconsole.log(modPow(2n, 100n, 1000n).toString(), (12345 * 67890 % 97).toString());\n'),
               "376 31\n",
               [q("Why take the remainder after every multiplication?", "The numbers stay small instead of growing without limit", ["The remainder makes the answer exact", "Multiplying large numbers is not allowed"], "Taking a remainder early never changes the final remainder."),
                q("About how many rounds does exponentiation by squaring need for a power of 1,000,000,000?", "About 30", ["About 1,000,000,000", "About 500"], "Halving the exponent each round reaches 0 after about 30 rounds.")],
               "mod-pow", ["power"]),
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
        courses.append({"slug": f"{lang}-advanced", "language": lang, "level": "advanced",
                        "title": f"{NAMES[lang]} Advanced: Dynamic Programming and Search",
                        "summary": SUMMARY[lang], "lessons": lessons})
    return courses
