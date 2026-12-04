// Example programs. Asteroid's lexer knows the whole Monkey token set; its
// parser so far understands let and return statements (it skips over the
// expression up to the semicolon), so the examples show both what works and
// where the parser stops.

export interface Example {
  id: string;
  title: string;
  blurb: string;
  source: string;
}

export const examples: Example[] = [
  {
    id: 'bindings',
    title: 'Let and return',
    blurb: 'The two statements the parser understands.',
    source: `let five = 5;
let ten = 10;
let answer = five * ten - 8;

return answer;
`,
  },
  {
    id: 'functions',
    title: 'Functions and calls',
    blurb: 'fn literals lex fully. The parser keeps the binding and skips to the first semicolon, here the one inside the body, so the closing }; is left over.',
    source: `let add = fn(x, y) {
  x + y;
};

let result = add(five, ten);
result;
`,
  },
  {
    id: 'operators',
    title: 'Operators and if/else',
    blurb: 'Two-character operators (==, !=) and keywords. The parser is still flat, so the return inside a block parses on its own.',
    source: `!-/*5;
5 < 10 > 5;

if (5 < 10) {
  return true;
} else {
  return false;
}

10 == 10;
10 != 9;
`,
  },
  {
    id: 'errors',
    title: 'Parser errors',
    blurb: 'let needs a name and an = sign; the parser reports what it expected.',
    source: `let x 5;
let = 10;
let 838383;
`,
  },
  {
    id: 'semicolons',
    title: 'A missing semicolon',
    blurb: 'Without a ; the parser reads the rest of the program as one expression.',
    source: `let x = 5
let y = 10
return x
`,
  },
  {
    id: 'illegal',
    title: 'Characters it does not know',
    blurb: 'No strings or floats yet: " and . lex as ILLEGAL, and x1 is two tokens.',
    source: `let name = "asteroid";
let pi = 3.14;
let x1 = 1;
`,
  },
];

export const defaultExample = examples[1]!;
