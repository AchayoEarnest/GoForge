#!/usr/bin/env python3
"""Regenerates database/seeds/courses.json. Every example's output is verified
in the sandbox by TestLessonExamples."""
import json, pathlib, hashlib

def q(prompt, right, wrong, why):
    opts = sorted([right, *wrong], key=lambda o: hashlib.sha256((prompt + o).encode()).hexdigest())
    return {"prompt": prompt, "options": opts, "answer": opts.index(right), "explanation": why}

def L(slug, module, title, text, example, output, quiz, challenge=""):
    return {"slug": slug, "module": module, "title": title, "text": text, "example": example,
            "output": output, "quiz": quiz, "challenge": challenge}

def go(body, imports='"fmt"', top=""):
    return f"package main\n\nimport {imports}\n\n{top}func main() {{\n{body}}}\n"

GO = [
 L("hello", "Basics", "Your first program",
   "Every runnable Go program has a `main` package and a `main` function. Execution starts at the first line of `main`.\n\nThe `fmt` package prints text. `fmt.Println` writes its arguments and then starts a new line.",
   go('\tfmt.Println("Hello, Go!")\n'), "Hello, Go!\n",
   [q("Where does a Go program start running?", "In func main of package main", ["At the first line of the file", "In the import block"], "The runtime calls main.main after setting up packages."),
    q("What does fmt.Println do after printing?", "Starts a new line", ["Waits for input", "Ends the program"], "The ln stands for line.")]),
 L("variables", "Basics", "Variables and types",
   "A variable holds a value of one type. `:=` declares a variable and infers its type from the value. `var` declares one with an explicit type, starting at its zero value.\n\nGo refuses to compile a local variable that you declare and never use.",
   go('\tname := "Amina"\n\tvar age int\n\tage = 21\n\tfmt.Println(name, age)\n'), "Amina 21\n",
   [q("What is the value of x after `var x int`?", "0", ["nil", "It is undefined"], "Every type has a zero value. For int it is 0."),
    q("What happens to an unused local variable?", "The program does not compile", ["It is silently ignored", "It causes a crash when run"], "The compiler reports 'declared and not used'.")], "sum-two-numbers"),
 L("conditions", "Control flow", "Making decisions",
   "`if` runs a block only when its condition is true. Braces are required and parentheses around the condition are not needed.\n\n`switch` compares several cases, and Go stops after the first match without needing `break`.",
   go('\tscore := 72\n\tif score >= 50 {\n\t\tfmt.Println("pass")\n\t} else {\n\t\tfmt.Println("fail")\n\t}\n'), "pass\n",
   [q("Do Go switch cases fall through by default?", "No, only the matched case runs", ["Yes, always", "Only the default case does"], "Use the fallthrough keyword if you really want it."),
    q("Which condition is true when n is even?", "n%2 == 0", ["n/2 == 0", "n%2 = 0"], "% gives the remainder, and == compares.")]),
 L("loops", "Control flow", "Repeating with for",
   "Go has a single loop keyword, `for`. The three parts are a start, a condition and a step.\n\n`for i := range 3` counts 0, 1, 2.",
   go('\tfor i := 1; i <= 3; i++ {\n\t\tfmt.Println(i)\n\t}\n'), "1\n2\n3\n",
   [q("How many times does `for i := range 3` run?", "3", ["2", "4"], "i takes the values 0, 1 and 2."),
    q("Which loop keywords does Go have?", "Only for", ["for and while", "for, while and do"], "A for with just a condition behaves like while.")], "fizzbuzz"),
 L("functions", "Building blocks", "Functions",
   "A function names a piece of work. Parameter and result types come after the names.\n\nA function can return more than one value, which is how Go reports errors.",
   go('\tq, r := divide(17, 5)\n\tfmt.Println(q, r)\n', top="func divide(a, b int) (int, int) {\n\treturn a / b, a % b\n}\n\n"), "3 2\n",
   [q("What is 17 / 5 with int values?", "3", ["3.4", "4"], "Integer division discards the remainder."),
    q("Can a Go function return two values?", "Yes", ["No", "Only inside a struct"], "Multiple results are part of the language.")], "average"),
 L("collections", "Building blocks", "Slices and maps",
   "A slice is a growable list. `append` returns a new slice, so assign the result back.\n\nA map stores values by key. Reading a missing key gives the zero value.",
   go('\tnums := []int{3, 1}\n\tnums = append(nums, 2)\n\tages := map[string]int{"Ali": 30}\n\tfmt.Println(nums, len(nums), ages["Zed"])\n'), "[3 1 2] 3 0\n",
   [q("What does reading a missing key from a map[string]int give?", "0", ["A crash", "nil"], "You get the zero value of the value type."),
    q("Why write `s = append(s, v)`?", "append returns the updated slice", ["It sorts the slice", "Slices cannot be changed"], "The result may point to a new backing array.")], "word-frequency"),
]

PY = [
 L("hello", "Basics", "Your first program",
   "Python runs a file from the top, one line at a time. `print` writes its arguments and then starts a new line.\n\nText in quotes is called a string.",
   'print("Hello, Python!")\n', "Hello, Python!\n",
   [q("In what order does Python run a file?", "Top to bottom", ["The main function first", "Alphabetically"], "There is no required main function."),
    q("Which of these is a string?", '"42"', ["42", "4.2"], "Quotes make it text.")]),
 L("variables", "Basics", "Variables and types",
   "A variable is a name for a value. You do not declare its type: the value has one.\n\n`input()` always returns a string, so convert it with `int` or `float` before doing arithmetic.",
   'name = "Amina"\nage = 21\nprint(name, age + 1)\n', "Amina 22\n",
   [q('What is "2" + "3"?', '"23"', ["5", "An error"], "Adding strings joins them."),
    q("What type does input() return?", "str", ["int", "It depends on what was typed"], "Convert it yourself.")], "sum-two-numbers"),
 L("conditions", "Control flow", "Making decisions",
   "`if`, `elif` and `else` choose what runs. The indented lines belong to the block, so indentation is part of the syntax.",
   'score = 72\nif score >= 80:\n    print("great")\nelif score >= 50:\n    print("pass")\nelse:\n    print("fail")\n', "pass\n",
   [q("What marks the body of an if block?", "Indentation", ["Braces", "The word end"], "Use four spaces."),
    q("Which operator tests equality?", "==", ["=", "equals"], "A single = assigns.")]),
 L("loops", "Control flow", "Loops",
   "`for` walks through a sequence. `range(1, 4)` produces 1, 2 and 3: the end is not included.\n\n`while` repeats as long as a condition stays true.",
   'for i in range(1, 4):\n    print(i)\n', "1\n2\n3\n",
   [q("Which numbers does range(3) produce?", "0, 1, 2", ["1, 2, 3", "0, 1, 2, 3"], "It starts at 0 and stops before 3."),
    q("When does a while loop stop?", "When its condition becomes false", ["After ten rounds", "When it reaches the end of the file"], "A condition that never changes loops forever.")], "fizzbuzz"),
 L("functions", "Building blocks", "Functions",
   "`def` creates a function. `return` sends a value back to the caller. A function without `return` gives `None`.",
   'def area(width, height=1):\n    return width * height\n\nprint(area(3, 4), area(5))\n', "12 5\n",
   [q("What does a function without return give back?", "None", ["0", "An empty string"], "None means no value."),
    q("In `def f(a, b=2)`, what is b when you call f(1)?", "2", ["1", "An error"], "b has a default value.")], "average"),
 L("collections", "Building blocks", "Lists and dictionaries",
   "A list keeps items in order, and `append` adds to the end. A dictionary stores values by key.\n\n`get` reads a key and returns a fallback when it is missing.",
   'nums = [3, 1]\nnums.append(2)\nages = {"Ali": 30}\nprint(nums, len(nums), ages.get("Zed", 0))\n', "[3, 1, 2] 3 0\n",
   [q("What is the first index of a list?", "0", ["1", "-1"], "-1 refers to the last item."),
    q("What does ages['Zed'] do if the key is missing?", "Raises KeyError", ["Returns 0", "Returns None"], "Use get for a fallback.")], "word-frequency"),
]

def js_course(ts):
    T = (lambda s: s) if ts else (lambda s: "")
    lessons = [
     L("hello", "Basics", "Your first program",
       ("TypeScript is JavaScript with types. The compiler checks the types and then emits JavaScript, which runs.\n\n" if ts else "JavaScript runs statements from top to bottom. This course runs it with Node.js, outside a web page.\n\n") + "`console.log` prints its arguments and starts a new line.",
       f'console.log("Hello, {"TypeScript" if ts else "JavaScript"}!");\n', f'Hello, {"TypeScript" if ts else "JavaScript"}!\n',
       [q("Which call prints to the console?", "console.log", ["print", "echo"], "console is a built-in object."),
        q("What happens before TypeScript code runs?" if ts else "What does Node.js let you do?",
          "It is type checked and turned into JavaScript" if ts else "Run JavaScript outside a browser",
          ["The browser checks types while it runs", "Nothing, it runs directly"] if ts else ["Style web pages", "Compile Go programs"],
          "Types exist only at compile time." if ts else "Node.js is a JavaScript runtime.")]),
     L("variables", "Basics", "Variables and types",
       ("Add a type after the name with a colon. Often the compiler can infer it for you. `const` cannot be reassigned, `let` can." if ts else "`const` creates a name that cannot be reassigned, `let` one that can. Template literals in backticks insert values with `${...}`."),
       f'const name{T(": string")} = "Amina";\nlet age{T(": number")} = 21;\nage += 1;\nconsole.log(`${{name}} ${{age}}`);\n', "Amina 22\n",
       [q("What does `const x = 1; x = 2;` do?", "Fails with an error", ["Sets x to 2", "Creates a second x"], "const bindings cannot be reassigned."),
        q("What does the compiler say about `const n: number = 'a'`?" if ts else "What is '2' + 3?",
          "Type error" if ts else "'23'", ["Nothing", "It converts it to 0"] if ts else ["5", "An error"],
          "A string is not assignable to number." if ts else "The number is converted to a string.")], "sum-two-numbers"),
     L("conditions", "Control flow", "Making decisions",
       "`if` and `else` choose which block runs. Compare with `===`, which does not convert types."
       + ("\n\nInside an `if (typeof x === 'string')` block the compiler knows x is a string. This is called narrowing." if ts else ""),
       f'const score{T(": number")} = 72;\nif (score >= 50) {{\n  console.log("pass");\n}} else {{\n  console.log("fail");\n}}\n', "pass\n",
       [q("Which comparison does not convert types?", "===", ["==", "="], "Prefer === in almost every case."),
        q("Which of these counts as false in an if?", "0", ["'0'", "[]"], "A non-empty string and any array are truthy.")]),
     L("loops", "Control flow", "Loops",
       "A `for` loop has a start, a condition and a step. `for ... of` visits each item in an array.",
       'for (let i = 1; i <= 3; i++) {\n  console.log(i);\n}\n', "1\n2\n3\n",
       [q("What does `i++` do?", "Adds one to i", ["Doubles i", "Compares i with itself"], "It is shorthand for i += 1."),
        q("Which loop gives each value of an array?", "for ... of", ["for ... in", "if ... of"], "for ... in gives keys, not values.")], "fizzbuzz"),
     L("functions", "Building blocks", "Functions",
       "Arrow functions are a short way to write functions. With no braces, the expression is returned."
       + (" Annotate the parameters, and the compiler checks every call." if ts else ""),
       f'const area = (w{T(": number")}, h{T(": number")} = 1){T(": number")} => w * h;\nconsole.log(area(3, 4), area(5));\n', "12 5\n",
       [q("What does `(a) => a * 2` return for 4?", "8", ["undefined", "4"], "The expression after the arrow is the result."),
        q("What happens with `area('3', 4)`?" if ts else "What does a function without return give?",
          "It does not compile" if ts else "undefined", ["It returns 12", "It returns '3333'"] if ts else ["null", "0"],
          "The argument type is wrong." if ts else "undefined is the default result.")], "average"),
     L("collections", "Building blocks", "Interfaces and arrays" if ts else "Arrays and objects",
       ("An `interface` describes the shape of an object. `number[]` is an array of numbers." if ts else "An array keeps items in order, and `push` adds to the end. An object stores values by key. `??` supplies a fallback for a missing value."),
       ('interface User {\n  name: string;\n  age: number;\n}\n\nconst users: User[] = [{ name: "Ali", age: 30 }];\nusers.push({ name: "Zed", age: 25 });\nconsole.log(users.map((u) => u.name).join(", "));\n' if ts
        else 'const nums = [3, 1];\nnums.push(2);\nconst ages = { Ali: 30 };\nconsole.log(nums.join(","), nums.length, ages["Zed"] ?? 0);\n'),
       "Ali, Zed\n" if ts else "3,1,2 3 0\n",
       [q("What does an interface produce in the emitted JavaScript?" if ts else "What does reading a missing object key give?",
          "Nothing" if ts else "undefined", ["A class", "An object"] if ts else ["An error", "0"],
          "Interfaces exist only for the type checker." if ts else "Use ?? to provide a fallback."),
        q("What does map return?", "A new array", ["The same array, changed", "A single value"], "Use reduce for a single value.")], "word-frequency"),
    ]
    return lessons

courses = [
    {"slug": "go-beginner", "language": "go", "level": "beginner", "title": "Go for Beginners", "summary": "Write, compile and run your first Go programs.", "lessons": GO},
    {"slug": "python-beginner", "language": "python", "level": "beginner", "title": "Python for Beginners", "summary": "Start programming with clear, readable Python.", "lessons": PY},
    {"slug": "javascript-beginner", "language": "javascript", "level": "beginner", "title": "JavaScript for Beginners", "summary": "Learn the language of the web, running on Node.js.", "lessons": js_course(False)},
    {"slug": "typescript-beginner", "language": "typescript", "level": "beginner", "title": "TypeScript for Beginners", "summary": "JavaScript with types that catch mistakes early.", "lessons": js_course(True)},
]
import intermediate
courses += intermediate.build(L, q, go)
import advanced
courses += advanced.build(L, q, go)
out = pathlib.Path(__file__).parent.parent / "database/seeds/courses.json"
out.write_text(json.dumps(courses, indent=1, ensure_ascii=False) + "\n")
print(sum(len(c["lessons"]) for c in courses), "lessons")
