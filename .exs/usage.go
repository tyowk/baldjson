package main

import (
	"bytes"
	"fmt"
	"github.com/tyowk/baldjson/bald"
	"os"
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

func main() {
	fmt.Println("DEMO")
	fmt.Println()
	fmt.Println("1. Unmarshal: .bald file to Go struct")
	var person Person
	if err := bald.UnmarshalFile(".exs/sample.bald", &person); err != nil {
		fmt.Fprintln(os.Stderr, "unmarshal error:", err)
		os.Exit(1)
	}
	fmt.Printf("Name:   %s\n", person.Name)
	fmt.Printf("Age:    %d\n", person.Age)
	fmt.Printf("Active: %v\n", person.Active)
	fmt.Printf("Score:  %.1f\n", person.Score)
	fmt.Printf("City:   %s\n", person.Address.City)
	fmt.Printf("Tags:   %v\n", person.Tags)
	fmt.Printf("Bio:    %s\n", person.Bio)
	fmt.Println()

	fmt.Println("2. Unmarshal: bald bytes Go struct)")
	baldSrc := []byte(`(
            name: Jane Doe;
            age: 76;
            active: true;
        )`)
	var p2 struct {
		Name   string `json:"name"`
		Age    int    `json:"age"`
		Active bool   `json:"active"`
	}
	if err := bald.Unmarshal(baldSrc, &p2); err != nil {
		fmt.Fprintln(os.Stderr, "unmarshal error:", err)
		os.Exit(1)
	}
	fmt.Printf("Name: %s, Age: %d, Active: %v\n", p2.Name, p2.Age, p2.Active)
	fmt.Println()

	fmt.Println("3. Marshal (Go struct to BaldJSON)")
	type SimpleConfig struct {
		AppName string   `json:"app_name"`
		Version string   `json:"version"`
		Debug   bool     `json:"debug"`
		Port    int      `json:"port"`
		Tags    []string `json:"tags"`
	}
	cfg := SimpleConfig{
		AppName: "my-service-uwu-miaw",
		Version: "1.2.3",
		Debug:   false,
		Port:    8080,
		Tags:    []string{"production", "v2", "stable"},
	}
	baldBytes, err := bald.Marshal(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "marshal error:", err)
		os.Exit(1)
	}
	fmt.Println(string(baldBytes))

	fmt.Println("4. ToJSON (bald bytes to JSON)")
	serverBald := []byte(`(
            server: (
                host: localhost;
                port: 9000;
                tls: true;
                );
            workers: 4;
            tags: [alpha; beta; stable];
        )`)
	jsonBytes, err := bald.ToJSON(serverBald)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ToJSON error:", err)
		os.Exit(1)
	}
	fmt.Println(string(jsonBytes))

	fmt.Println("5. FromJSON (JSON to BaldJSON)")
	jsonSrc := []byte(`{"name":"MJ","age":30,"roles":["admin","user"],"active":true}`)
	baldOut, err := bald.FromJSON(jsonSrc)
	if err != nil {
		fmt.Fprintln(os.Stderr, "FromJSON error:", err)
		os.Exit(1)
	}
	fmt.Println(string(baldOut))

	fmt.Println("6. Decoder streaming API")
	inline := []byte(`(name: Bobbie; score: 42; active: false;)`)
	dec := bald.NewDecoder(bytes.NewReader(inline))
	var decoded map[string]any
	if err := dec.Decode(&decoded); err != nil {
		fmt.Fprintln(os.Stderr, "decode error:", err)
	} else {
		fmt.Printf("Decoded: name=%v  score=%v  active=%v\n",
			decoded["name"], decoded["score"], decoded["active"])
	}
	fmt.Println()

	fmt.Println("7. Encoder streaming API")
	enc := bald.NewEncoder(os.Stdout)
	enc.SetIndent(4)
	if err := enc.Encode(map[string]any{
		"language": "BaldJSON",
		"version":  "0.2.0",
		"features": []any{"no-quotes", "semicolons", "nested-objects", "comments"},
	}); err != nil {
		fmt.Fprintln(os.Stderr, "encode error:", err)
	}

	fmt.Println("8. Round-trip (struct to bald to struct again, idk)")
	original := SimpleConfig{
		AppName: "roundtrip-test-miaw-miaw",
		Version: "0.0.1",
		Debug:   true,
		Port:    3000,
		Tags:    []string{"test", "dev"},
	}
	baldRaw, _ := bald.Marshal(original)
	fmt.Println("  Bald form:\n" + indent(string(baldRaw), "    "))

	var recovered SimpleConfig
	if err := bald.Unmarshal(baldRaw, &recovered); err != nil {
		fmt.Fprintln(os.Stderr, "round-trip unmarshal:", err)
		os.Exit(1)
	}
	fmt.Printf("  Recovered: %+v\n", recovered)
	ok := original.AppName == recovered.AppName &&
		original.Version == recovered.Version &&
		original.Debug == recovered.Debug &&
		original.Port == recovered.Port &&
		len(original.Tags) == len(recovered.Tags)
	if ok {
		fmt.Println("  dw, Round-trip successful")
	} else {
		fmt.Println("  yntw, Round-trip MISMATCH")
		os.Exit(1)
	}
}

func indent(s, prefix string) string {
	out := ""
	for _, line := range splitLines(s) {
		out += prefix + line + "\n"
	}
	return out
}

func splitLines(s string) []string {
	var lines []string
	cur := ""
	for _, r := range s {
		if r == '\n' {
			lines = append(lines, cur)
			cur = ""
		} else {
			cur += string(r)
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}
