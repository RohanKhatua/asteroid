// Example programs. Everything here runs on Asteroid as it is: integers,
// booleans, strings, arrays, hashes, first-class functions and the builtins
// len, first, last, rest, push and puts. There are no loops, so iteration is
// recursion.

export interface Example {
  id: string;
  title: string;
  blurb: string;
  source: string;
}

export const examples: Example[] = [
  {
    id: 'map-reduce',
    title: 'map and reduce',
    blurb: 'Higher-order functions written in Asteroid itself, with recursion standing in for loops.',
    source: `let map = fn(arr, f) {
  let iter = fn(arr, acc) {
    if (len(arr) == 0) {
      acc
    } else {
      iter(rest(arr), push(acc, f(first(arr))))
    }
  };
  iter(arr, [])
};

let reduce = fn(arr, initial, f) {
  let iter = fn(arr, result) {
    if (len(arr) == 0) {
      result
    } else {
      iter(rest(arr), f(result, first(arr)))
    }
  };
  iter(arr, initial)
};

let numbers = [1, 2, 3, 4, 5];
let squares = map(numbers, fn(x) { x * x });
puts(squares);

let sum = fn(arr) { reduce(arr, 0, fn(total, x) { total + x }) };
sum(squares);
`,
  },
  {
    id: 'closures',
    title: 'Closures and counters',
    blurb: 'Functions remember the environment they were made in. Values never change, so a counter hands back the next counter.',
    source: `let makeAdder = fn(x) {
  fn(y) { x + y }
};
let addTen = makeAdder(10);
puts(addTen(5));

let counter = fn(count) {
  {
    "count": count,
    "next": fn() { counter(count + 1) }
  }
};

let c = counter(0);
let third = c["next"]()["next"]()["next"]();
puts(c["count"]);
third["count"];
`,
  },
  {
    id: 'fibonacci',
    title: 'Recursive Fibonacci',
    blurb: 'The classic recursive definition, plus an array of the first fifteen numbers built with push.',
    source: `let fibonacci = fn(n) {
  if (n < 2) {
    return n;
  }
  fibonacci(n - 1) + fibonacci(n - 2)
};

let upTo = fn(n, acc) {
  if (len(acc) == n) {
    acc
  } else {
    upTo(n, push(acc, fibonacci(len(acc))))
  }
};

puts(upTo(15, []));
fibonacci(20);
`,
  },
  {
    id: 'hashes',
    title: 'Hashes and strings',
    blurb: 'Hash literals with string, integer and boolean keys, string concatenation, and the array builtins.',
    source: `let people = [
  {"name": "Ada", "born": 1815, "languages": ["Analytical Engine"]},
  {"name": "Grace", "born": 1906, "languages": ["COBOL", "FLOW-MATIC"]}
];

let describe = fn(person) {
  person["name"] + " knew " + first(person["languages"])
};

puts(describe(first(people)));
puts(describe(last(people)));

let ages = {1815: "Ada", 1906: "Grace", true: "yes"};
puts(ages[1906]);

let grace = people[1];
len(grace["name"]) + len(grace["languages"]);
`,
  },
  {
    id: 'errors',
    title: 'Runtime errors',
    blurb: 'Errors stop the program and point at the expression that caused them. Fix one to reach the next.',
    source: `let greet = fn(name) {
  "Hello, " + name
};

puts(greet("Asteroid"));

let scores = {"ada": 10, "grace": 12};
puts(scores["ada"] + scores["linus"]);
`,
  },
  {
    id: 'runaway',
    title: 'A runaway program',
    blurb: 'fibonacci(35) takes far too long. After 2 seconds the page kills the Web Worker running the interpreter and starts a fresh one; the tab stays responsive.',
    source: `let fibonacci = fn(n) {
  if (n < 2) { n } else { fibonacci(n - 1) + fibonacci(n - 2) }
};

fibonacci(35);
`,
  },
];

export const defaultExample = examples[0]!;
