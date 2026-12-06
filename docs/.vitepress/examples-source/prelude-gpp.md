# GPP prelude

implicit slice, string, and map helpers from the GPP prelude.

Run it from the repository root:

```bash
gpp run examples/prelude.gpp
```

## `prelude.gpp`

```go
package main

import "fmt"

class User {
	Name string
	Active bool
}

func main() {
	scores := []int{1, 2, 3, 4}
	total := scores.Reduce(0, (sum, score) => sum + score)
	runningTotals := scores.Scan(0, (sum, score) => sum + score)
	passed, failed := scores.Partition(score => score >= 3)
	flattened := scores.FlatMap(score => []int{score, score * 10})
	smallScores := scores.TakeWhile(score => score < 3)
	remainingScores := scores.DropWhile(score => score < 3)
	if total != 10 || len(runningTotals) != 5 || runningTotals[4] != 10 {
		panic("Reduce or Scan returned the wrong values")
	}
	if len(passed) != 2 || passed[0] != 3 || len(failed) != 2 || failed[1] != 2 {
		panic("Partition did not preserve order")
	}
	if len(flattened) != 8 || flattened[3] != 20 {
		panic("FlatMap did not flatten in order")
	}
	if len(smallScores) != 2 || len(remainingScores) != 2 || remainingScores[0] != 3 {
		panic("TakeWhile or DropWhile returned the wrong slice")
	}
	groups := []int{1, 1, 2, 2, 1}.GroupBy(value => value)
	if len(groups) != 3 || len(groups[0]) != 2 || len(groups[1]) != 2 || len(groups[2]) != 1 {
		panic("GroupBy should group consecutive equal keys")
	}
	paired := []string{"Ada", "Lin"}.Zip([]int{37, 42, 99})
	labels := []string{"Ada", "Lin"}.ZipWith([]int{37, 42, 99}, (name, age) => fmt.Sprintf("%s:%d", name, age))
	if len(paired) != 2 || paired[1].First != "Lin" || paired[1].Second != 42 || labels[0] != "Ada:37" {
		panic("Zip or ZipWith did not pair corresponding values")
	}
	fmt.Println(total, runningTotals, passed, failed, flattened, groups, paired, labels)

	users := []*User{User("Cara", true), User("Bob", false), User("Ada", true)}
	emptyUsers := []*User{}
	if !users.Any() || emptyUsers.Any() {
		panic("Any() should report whether a slice has elements")
	}
	active := users.Filter(user => user.Active)
	found, ok := users.Find(user => user.Name == "Bob")
	users.SortBy(user => user.Name)
	users.Each(user => println(user.Name))
	users.ReverseBy(user => user.Name)
	users.Each(user => println(user.Name))
	users = users.DeleteBy(user => !user.Active)
	users.Each(user => println(user.Name))

	names := []string{"Cara", "Ada", "Bob"}
	names = names.Append("Eve")
	names = names.Prepend("Zoe")
	numbers := []int{3, 1, 2, 2}
	numbers = numbers.Append(4)
	numbers = numbers.Prepend(0)
	if numbers[0] != 0 || numbers[1] != 3 || numbers[5] != 4 {
		panic("Append or Prepend placed values incorrectly")
	}
	uniqueNumbers := numbers.Unique()
	if len(uniqueNumbers) != 5 || uniqueNumbers[0] != 0 || uniqueNumbers[1] != 3 || uniqueNumbers[2] != 1 || uniqueNumbers[3] != 2 || uniqueNumbers[4] != 4 {
		panic("Unique did not preserve first occurrence order")
	}
	last, numbers, popped := numbers.Pop()
	if !popped || last != 4 || len(numbers) != 5 || numbers[4] != 2 {
		panic("Pop returned the wrong value or remainder")
	}
	beforeShuffle := numbers.Take(len(numbers))
	numbers.Shuffle()
	sample := numbers.Sample()
	if len(sample) != 1 || (sample[0] != 0 && sample[0] != 1 && sample[0] != 2 && sample[0] != 3) {
		panic("Sample() should return one element from the slice")
	}
	allSamples := numbers.Sample(n: len(numbers) + 2)
	if len(allSamples) != len(numbers) {
		panic("Sample(n) should cap the result at the slice length")
	}
	for _, number := range numbers {
		sourceCount := 0
		sampleCount := 0
		for _, value := range numbers {
			if value == number {
				sourceCount++
			}
		}
		for _, value := range allSamples {
			if value == number {
				sampleCount++
			}
		}
		if sampleCount != sourceCount {
			panic("Sample(n) should return every element when n exceeds the slice length")
		}
	}
	numbers.Sort()
	beforeShuffle.Sort()
	for index := range numbers {
		if numbers[index] != beforeShuffle[index] {
			panic("Shuffle changed the slice elements")
		}
	}
	min, hasMin := numbers.Min()
	numbers.SortDesc()
	max, hasMax := numbers.Max()

	config := map(port: "8080", host: "localhost")
	port, portFound := config.Get("port")
	missingHost, hostFound := config.Get("missing")
	fallbackHost := config.Get("missing", "localhost")
	if !portFound || port != "8080" || hostFound || missingHost != "" || fallbackHost != "localhost" {
		panic("map Get overloads returned the wrong value or presence flag")
	}
	config.Each((key, value) => println(key, value))
	if len(config.Keys()) != 2 || len(config.Values()) != 2 {
		panic("map Keys or Values returned the wrong number of entries")
	}
	if !config.Delete("host") || config.Delete("missing") || config.Has("host") {
		panic("map Delete did not report or remove the expected key")
	}
	fmt.Println(
		users.Any(user => user.Active),
		users.All(user => user.Active),
		len(active), found.Name, ok,
		names.Contains("Ada"), names.Index("Bob"),
		last, popped, sample, len(sample) == 1, len(uniqueNumbers),
		min, hasMin, max, hasMax,
		config.Has("port"), config.Get("host", "localhost"),
		"   ".IsBlank(), " name ".IsBlank(), "name".Empty(),
	)

	names.Each(name => println(name))
	names.Reverse()
	names.Each(name => println(name))
	names.Sort((left, right) => left < right)
	empty := []int{}
	emptyValue, emptyRest, emptyPop := empty.Pop()
	if emptyPop || emptyValue != 0 || len(emptyRest) != 0 {
		panic("Pop should report an empty slice")
	}
	emptySample := empty.Sample()
	if len(emptySample) != 0 || len(empty.Sample(2)) != 0 {
		panic("Sample should report an empty slice")
	}
}
```
