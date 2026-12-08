# BaldJSON

A JSON-like format with no quote soup and no trailing comma drama.

```
# comments: # line, // line, /* block */

(
    name: Gojoe;
    age: 250;
    active: true;
    score: 98.6;
    nothing: null;

    address: (
        street: 123 Sayang Kamu;
        city: Jakerdahh;
    );

    tags: [developer; open-source; 42; true];

    objects-in-array: [
        (name: Udin; role: admin;);
        (name: Agus; role: user;);
    ];

    bio: Multi-word strings need no quotes
         and can span multiple lines;

    escaped: "Use \"quotes\" for special chars\nand escapes";
)
```

## Rules

| Concept    | BaldJSON                           | JSON                  |
|------------|------------------------------------|-----------------------|
| Object     | `( key: val; ... )`                | `{ "key": val, ... }` |
| Array      | `[ item; item; ... ]`              | `[ item, item, ... ]` |
| String     | `hello world` or `"hi"`            | `"hello world"`       |
| Number     | JSON number grammar                | same                  |
| Boolean    | `true` / `false`                   | same                  |
| Null       | `null` / `nil` / `none`            | `null`                |
| Separator  | `;`                                | `,`                   |

- Every pair and array item ends with `;`. It may be omitted before the closing `)` or `]`.
- The root can be `( ... )`, `[ ... ]`, a bare list of `key: value;` pairs, or a single value. An empty document is `{}`.
- `#`, `//` and `/*` start a comment anywhere outside quotes, even in the middle of an unquoted value. Quote text that contains them.
- Unquoted strings run until `;`, `)` or `]`, may span lines, and have their whitespace collapsed to single spaces. They cannot contain `: ; ( ) [ ]` or `"`. Wrap those in quotes.
- Unquoted text is a number only if it matches the JSON number grammar (`007`, `1.2.3`, `2026-12-08` are strings). `true`, `false`, `null`, `nil`, `none` are case-insensitive keywords. Quote them to get strings.
- Keys are bare (no spaces or reserved characters) or quoted. Duplicate keys are an error.
- Quoted strings support `\" \\ \/ \n \r \t \b \f \uXXXX` (with surrogate pairs). Unknown escapes and unterminated strings are errors.
- Input must be valid UTF-8. A leading BOM is ignored. Nesting is limited to 512 levels.

## Go

```go
import "github.com/tyowk/baldjson/bald"

bald.Unmarshal(data, &v)
bald.UnmarshalFile("config.bald", &v)
bald.Marshal(v)
bald.MarshalIndent(v, 0)
bald.ToJSON(data)
bald.FromJSON(data)
bald.Valid(data)
bald.NewDecoder(r).Decode(&v)
bald.NewEncoder(w).Encode(v)
```

`MarshalIndent(v, 0)` and `FromJSONIndent(data, 0)` produce compact output for API responses. Struct field order is preserved, and big integers keep every digit.

Marshal always quotes strings that would not survive a round trip, so `Unmarshal(Marshal(x))` equals `x`.

## CLI

```bash
./build.sh
bin/baldjson file.bald
bin/baldjson --indent 0 file.bald
bin/baldjson --validate file.bald
bin/baldjson --json data.json
bin/baldjson -o out.json file.bald
cat file.bald | bin/baldjson -
```

## Tests

```bash
go test ./...
go test ./bald -run '^$' -fuzz FuzzParse -fuzztime 30s
go test ./bald -run '^$' -fuzz FuzzString -fuzztime 30s
```
