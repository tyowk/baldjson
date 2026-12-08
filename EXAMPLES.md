# BaldJSON examples

Every output below was produced by running the CLI (`baldjson --indent 0 -`).

## 1. Basics: object, types

```
(
    name: Gojoe;
    age: 250;
    score: 98.6;
    active: true;
    nothing: null;
)
```

JSON:

```json
{"name":"Gojoe","age":250,"score":98.6,"active":true,"nothing":null}
```

## 2. Strings: unquoted, multi-word, multi-line

```
(
    city: Bandar Lampung;
    street: 123 Sayang Kamu;
    bio: Software engineer who loves
         clean syntax;
)
```

JSON:

```json
{"city":"Bandar Lampung","street":"123 Sayang Kamu","bio":"Software engineer who loves clean syntax"}
```

## 3. Strings: quoted with escapes and unicode

```
(
    a: "Say \"hi\"\nnew line\ttab";
    b: "path\\to\\file";
    c: "caf\u00e9 \ud83d\ude00";
    d: "";
    e: "http://example.com:8080/a?b=c";
)
```

JSON:

```json
{"a":"Say \"hi\"\nnew line\ttab","b":"path\\to\\file","c":"café 😀","d":"","e":"http://example.com:8080/a?b=c"}
```

## 4. Forcing a string: quote anything that looks like another type

```
(
    id: "42";
    flag: "true";
    nothing: "null";
    padded: "  spaces  ";
)
```

JSON:

```json
{"id":"42","flag":"true","nothing":"null","padded":"  spaces  "}
```

## 5. Numbers (JSON grammar) vs strings

```
(
    int: 42;
    negative: -7;
    float: 3.14;
    exp: 1e3;
    bigint: 9007199254740993;
    version: 1.2.3;
    zero_padded: 007;
    date: 2026-12-08;
    address: 123 Main St;
)
```

JSON:

```json
{"int":42,"negative":-7,"float":3.14,"exp":1e3,"bigint":9007199254740993,"version":"1.2.3","zero_padded":"007","date":"2026-12-08","address":"123 Main St"}
```

## 6. Null spellings and booleans (case-insensitive)

```
(
    a: null;
    b: nil;
    c: none;
    d: NULL;
    e: True;
    f: FALSE;
)
```

JSON:

```json
{"a":null,"b":null,"c":null,"d":null,"e":true,"f":false}
```

## 7. Arrays: mixed, nested, objects inside

```
(
    tags: [developer; open-source; 42; true; "bald json"];
    matrix: [
        [1; 2; 3];
        [4; 5; 6];
    ];
    users: [
        (name: Udin; role: admin;);
        (name: Agus; role: user;);
    ];
    empty: [];
)
```

JSON:

```json
{"tags":["developer","open-source",42,true,"bald json"],"matrix":[[1,2,3],[4,5,6]],"users":[{"name":"Udin","role":"admin"},{"name":"Agus","role":"user"}],"empty":[]}
```

## 8. Empty and nested objects

```
(
    empty: ();
    server: (
        host: localhost;
        port: 4444;
        tls: false;
        limits: (max: 100; timeout: 30;);
    );
)
```

JSON:

```json
{"empty":{},"server":{"host":"localhost","port":4444,"tls":false,"limits":{"max":100,"timeout":30}}}
```

## 9. Keys: bare and quoted

```
(
    simple: 1;
    with-dash: 2;
    with_underscore: 3;
    with.dot: 4;
    "has space": 5;
    "with:colon": 6;
    "": 7;
)
```

JSON:

```json
{"simple":1,"with-dash":2,"with_underscore":3,"with.dot":4,"has space":5,"with:colon":6,"":7}
```

## 10. Comments

```
# hash comment
// line comment
/* block
   comment */
(
    a: 1; // trailing
    b: 2; # trailing
    /* inline */ c: 3;
    d: multi word /* inside */ value;
)
```

JSON:

```json
{"a":1,"b":2,"c":3,"d":"multi word value"}
```

## 11. Last semicolon is optional before ) and ]

```
(a: 1; b: [x; y; z])
```

JSON:

```json
{"a":1,"b":["x","y","z"]}
```

## 12. Compact one-liner

```
(name: Bobbie; score: 42; active: false;)
```

JSON:

```json
{"name":"Bobbie","score":42,"active":false}
```

## 13. Bare root object (no outer parentheses)

```
name: Bare Root;
port: 8080;
debug: true;
```

JSON:

```json
{"name":"Bare Root","port":8080,"debug":true}
```

## 14. Array root

```
[1; 2; three; (four: 4;);]
```

JSON:

```json
[1,2,"three",{"four":4}]
```

## 15. Scalar roots

```
hello world
```

JSON:

```json
"hello world"
```

## 16. Empty document

```

```

JSON:

```json
{}
```

## 17. Real world: API response

```
(
    status: ok;
    page: 1;
    total: 2;
    items: [
        (id: 1; title: First post; tags: [go; backend];);
        (id: 2; title: "Why: colons need quotes"; tags: [];);
    ];
    next: null;
)
```

JSON:

```json
{"status":"ok","page":1,"total":2,"items":[{"id":1,"title":"First post","tags":["go","backend"]},{"id":2,"title":"Why: colons need quotes","tags":[]}],"next":null}
```

## 18. Real world: app config

```
# config.bald
(
    app: my-service;
    version: "1.2.3";
    database: (
        url: "postgres://user:pass@localhost:5432/db";
        pool: 10;
    );
    features: [auth; metrics; "rate-limit"];
    debug: false;
)
```

JSON:

```json
{"app":"my-service","version":"1.2.3","database":{"url":"postgres://user:pass@localhost:5432/db","pool":10},"features":["auth","metrics","rate-limit"],"debug":false}
```

## Errors you will see

### Missing semicolon between pairs

```
(a: 1 b: 2;)
```

```
error: baldjson: -:1:8: unexpected ':' in an unquoted value, wrap the value in quotes
```

### Colon inside unquoted value

```
(url: http://example.com;)
```

```
error: baldjson: -:1:11: unexpected ':' in an unquoted value, wrap the value in quotes
```

### Missing value

```
(a: ;)
```

```
error: baldjson: -:1:5: missing value, found ';'
```

### Missing colon

```
(a 1;)
```

```
error: baldjson: -:1:4: expected ':' after key "a", found '1'
```

### Duplicate key

```
(a: 1; a: 2;)
```

```
error: baldjson: -:1:8: duplicate key "a"
```

### Unterminated string

```
(a: "oops;)
```

```
error: baldjson: -:1:5: unterminated string
```

### Unterminated object

```
(a: 1;
```

```
error: baldjson: -:1:7: unterminated object, missing ')'
```

### Unknown escape

```
(a: "\q";)
```

```
error: baldjson: -:1:8: invalid escape sequence \q
```

### Comment swallows the semicolon

```
(a: foo#bar;
 b: 1;)
```

```
error: baldjson: -:2:3: unexpected ':' in an unquoted value, wrap the value in quotes
```

## Go

```go
type User struct {
    Name string   `json:"name"`
    Tags []string `json:"tags"`
}

var u User
bald.Unmarshal([]byte("(name: Udin; tags: [a; b];)"), &u)

out, _ := bald.Marshal(u)
compact, _ := bald.MarshalIndent(u, 0)
js, _ := bald.ToJSON(out)
back, _ := bald.FromJSON(js)
ok := bald.Valid(out)

bald.NewEncoder(w).Encode(u)
bald.NewDecoder(r).Decode(&u)
```

## CLI

```bash
baldjson file.bald
baldjson --indent 0 file.bald
baldjson --validate file.bald
baldjson --json data.json
baldjson -o out.json file.bald
cat file.bald | baldjson -
```
