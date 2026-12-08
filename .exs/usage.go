package main

import (
	"bytes"
	"fmt"
	"os"

	"github.com/tyowk/baldjson/bald"
)

type Address struct {
	Street  string `json:"street"`
	City    string `json:"city"`
	Zip     int    `json:"zip"`
	Country string `json:"country"`
}

type Contact struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type ServerConfig struct {
	Host string `json:"host"`
	Port int    `json:"port"`
	TLS  bool   `json:"tls"`
}

type Limits struct {
	MaxConnections int `json:"maxConnections"`
	Timeout        int `json:"timeout"`
}

type AppConfig struct {
	Server ServerConfig `json:"server"`
	Limits Limits       `json:"limits"`
}

type Person struct {
	Name     string    `json:"name"`
	Age      int       `json:"age"`
	Active   bool      `json:"active"`
	Score    float64   `json:"score"`
	Nickname *string   `json:"nickname"`
	Address  Address   `json:"address"`
	Tags     []any     `json:"tags"`
	Contacts []Contact `json:"contacts"`
	Bio      string    `json:"bio"`
	Config   AppConfig `json:"config"`
}

type Service struct {
	AppName string   `json:"app_name"`
	Version string   `json:"version"`
	Debug   bool     `json:"debug"`
	Port    int      `json:"port"`
	Tags    []string `json:"tags"`
}

func check(step string, err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", step, err)
		os.Exit(1)
	}
}

func main() {
	fmt.Println("1. UnmarshalFile")
	var person Person
	check("unmarshal file", bald.UnmarshalFile(".exs/sample.bald", &person))
	fmt.Printf("%s, %d, active=%v, score=%.1f, city=%s\n", person.Name, person.Age, person.Active, person.Score, person.Address.City)
	fmt.Printf("tags=%v\nbio=%s\n\n", person.Tags, person.Bio)

	fmt.Println("2. Unmarshal")
	var p2 struct {
		Name   string `json:"name"`
		Age    int    `json:"age"`
		Active bool   `json:"active"`
	}
	check("unmarshal", bald.Unmarshal([]byte("(name: Jane Doe; age: 76; active: true;)"), &p2))
	fmt.Printf("%+v\n\n", p2)

	fmt.Println("3. Marshal")
	cfg := Service{
		AppName: "my-service",
		Version: "1.2.3",
		Port:    8080,
		Tags:    []string{"production", "v2", "true", "a: b", ""},
	}
	out, err := bald.Marshal(cfg)
	check("marshal", err)
	fmt.Println(string(out))

	fmt.Println("\n4. Compact marshal for API responses")
	out, err = bald.MarshalIndent(cfg, 0)
	check("marshal compact", err)
	fmt.Println(string(out))

	fmt.Println("\n5. ToJSON")
	js, err := bald.ToJSON([]byte("(server: (host: localhost; port: 9000; tls: true;); tags: [alpha; beta];)"))
	check("to json", err)
	fmt.Println(string(js))

	fmt.Println("\n6. FromJSON")
	out, err = bald.FromJSON([]byte(`{"name":"MJ","age":30,"roles":["admin","user"],"id":9007199254740993}`))
	check("from json", err)
	fmt.Println(string(out))

	fmt.Println("\n7. Decoder")
	var decoded map[string]any
	check("decode", bald.NewDecoder(bytes.NewReader([]byte("(name: Bobbie; score: 42; active: false;)"))).Decode(&decoded))
	fmt.Println(decoded)

	fmt.Println("\n8. Encoder")
	enc := bald.NewEncoder(os.Stdout)
	enc.SetIndent(2)
	check("encode", enc.Encode(map[string]any{"language": "BaldJSON", "features": []any{"no-quotes", "semicolons"}}))

	fmt.Println("\n9. Round trip")
	var recovered Service
	raw, err := bald.Marshal(cfg)
	check("marshal", err)
	check("unmarshal", bald.Unmarshal(raw, &recovered))
	fmt.Printf("%+v\n", recovered)
}
