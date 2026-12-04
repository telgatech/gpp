# Serialization

opt-in JSON/YAML/GOB serialization, generated class methods, renamed fields, ignored fields, and omitted empty fields. YAML uses `gopkg.in/yaml.v3`; run `go get gopkg.in/yaml.v3` in the generated module before running it.

Run it from the repository root:

```bash
gpp run examples/serialization.gpp
```

The YAML portion requires `gopkg.in/yaml.v3`; run `go get gopkg.in/yaml.v3` in the generated module before running the example.

## `serialization.gpp`

```go
package main

import (
	"fmt"
	"gpp/encoding"
)

enum Membership string {
	Basic
	Seller = "seller"
}

class Address @{encoding.Serializable} {
	City string
}

class User @{encoding.Serializable} {
	Id int @{encoding.Name("id")}
	Name string @{encoding.Name("name")}
	Password string @{encoding.Ignore}
	Nickname string @{encoding.OmitEmpty}
	Membership Membership
	Address *Address
}

func main() {
	user := User(
		Id: 1,
		Name: "Ada",
		Password: "private",
		Membership: Membership.Seller,
		Address: Address(City: "Paris"),
	)

	jsonData := user.ToJSON()
	decoded := User.FromJSON(jsonData)

	yamlData := user.ToYAML()
	yamlDecoded := User.FromYAML(yamlData)

	gobData := user.ToGOB()
	gobDecoded := User.FromGOB(gobData)

	fmt.Println(string(jsonData), decoded.Name, string(decoded.Membership), decoded.Address.City)
	fmt.Println(string(yamlData), yamlDecoded.Name, string(yamlDecoded.Membership), yamlDecoded.Address.City)
	fmt.Println(len(gobData), gobDecoded.Name, string(gobDecoded.Membership), gobDecoded.Address.City)
}
```
