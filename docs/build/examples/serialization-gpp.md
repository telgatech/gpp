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

class Admin : User {
	Role string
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
	admin := Admin(
		Id: 2,
		Name: "Grace",
		Password: "private",
		Membership: Membership.Seller,
		Address: Address(City: "London"),
		Role: "administrator",
	)
	adminJSONData := admin.ToJSON()
	decodedAdmin := Admin.FromJSON(adminJSONData)

	yamlData := user.ToYAML()
	yamlDecoded := User.FromYAML(yamlData)
	adminYAMLData := admin.ToYAML()
	yamlDecodedAdmin := Admin.FromYAML(adminYAMLData)

	gobData := user.ToGOB()
	gobDecoded := User.FromGOB(gobData)
	adminGOBData := admin.ToGOB()
	gobDecodedAdmin := Admin.FromGOB(adminGOBData)

	fmt.Println(string(jsonData), decoded.Name, string(decoded.Membership), decoded.Address.City)
	fmt.Println(string(yamlData), yamlDecoded.Name, string(yamlDecoded.Membership), yamlDecoded.Address.City)
	fmt.Println(len(gobData), gobDecoded.Name, string(gobDecoded.Membership), gobDecoded.Address.City)
	fmt.Println(string(adminJSONData), decodedAdmin.Name, decodedAdmin.Role, decodedAdmin.Address.City)
	fmt.Println(string(adminYAMLData), yamlDecodedAdmin.Name, yamlDecodedAdmin.Role, yamlDecodedAdmin.Address.City)
	fmt.Println(len(adminGOBData), gobDecodedAdmin.Name, gobDecodedAdmin.Role, gobDecodedAdmin.Address.City)
}
```
