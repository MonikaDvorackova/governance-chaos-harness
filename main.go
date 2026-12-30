package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
)

type Event struct {
	Gate     string
	Approved bool
}

func allowed(events []Event) bool {
	gates := map[string]bool{}
	for _, event := range events {
		if !event.Approved {
			return false
		}
		gates[event.Gate] = true
	}
	return gates["evaluation"] && gates["risk"] && gates["human"]
}

func checkTrials(seed int64, trials int) int {
	random := rand.New(rand.NewSource(seed))
	gates := []string{"evaluation", "risk", "human"}
	violations := 0
	for trial := 0; trial < trials; trial++ {
		events := make([]Event, random.Intn(8))
		for i := range events {
			events[i] = Event{gates[random.Intn(len(gates))], random.Intn(5) != 0}
		}
		seen := map[string]bool{}
		rejected := false
		for _, event := range events {
			seen[event.Gate] = seen[event.Gate] || event.Approved
			rejected = rejected || !event.Approved
		}
		expected := !rejected && seen["evaluation"] && seen["risk"] && seen["human"]
		if allowed(events) != expected {
			violations++
		}
	}
	return violations
}

func main() {
	seed := flag.Int64("seed", 17, "random seed")
	trials := flag.Int("trials", 50000, "number of trials")
	flag.Parse()
	if *trials <= 0 {
		fmt.Fprintln(os.Stderr, "trials must be positive")
		os.Exit(2)
	}
	violations := checkTrials(*seed, *trials)
	fmt.Printf("trials=%d invariant_violations=%d seed=%d\n", *trials, violations, *seed)
	if violations > 0 {
		os.Exit(1)
	}
}
