# BaldJSON

A human friendly (no), nonsense alternative to JSON.  
Write config and data files the way you actually think. no quote soup, no trailing comma shit drama.

## *\*cough\** Format

```json
# This is a comment, // and /* */ also work. cuz why not?

(
    name: Gojoe;
    age: 250;
    active: true;
    score: 98.6;
    nothing: null;

    address: (
        street: 123 Sayang Kamu;
        city:   Jakerdahh;
    );

    tags: [
        developer;
        open-source;
        42;
        true;
    ];

    nested-array: [
        [a; b; c];
        [1; 2; 3];
    ];

    objects-in-array: [
        ( name: Udin; role: admin; );
        ( name: Agus;   role: user;  );
    ];

    bio: Multi-word strings need no quotes
    they can even span multiple lines;

    escaped: "Use \"quotes\" for special chars\nand escapes";
)
```

## Da Rules

| Concept      | BaldJSON syntax         | JSON equivalent              |
|--------------|-------------------------|------------------------------|
| Object       | `( key: val; ... )`     | `{ "key": val, ... }`        |
| Array        | `[ item; item; ... ]`   | `[ item, item, ... ]`        |
| String       | `hello world` or `"hi"` | `"hello world"` / `"hi"`     |
| Number       | `42` / `3.14` / `-1`    | same                         |
| Boolean      | `true` / `false`        | same                         |
| Null         | `null` / `nil` / `none` | `null`                       |
| Terminator   | `;`                     | `,`                          |
| Comment      | `//` `/* */` `#`        | *(not in standard JSON)*     |

### Key rules

- **Semicolon is the only separator**, a statement only ends when you write `;` just like sql.
- **Unquoted strings** capture everything until `;` even across newlines.  
  They stop early only at `(`, `)`, `[`, `]`, or when the next token looks like a new key or whatever.
- **Type inference**: bare numbers to JSON number, `true`/`false` to boolean, `null`/`nil`/`none` to null.  
  If a "number" is followed by more words (`123 Main St`) the whole thing becomes a string.
- **Keys** can be bare identifiers (`myKey`) or quoted strings (`"my-key"`).

## Install

```bash
git clone github.com/tyowk/baldjson

cd baldjson
go build -o bin/baldjson ./cmd/baldjson/
```