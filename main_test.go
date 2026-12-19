package main
import "testing"
func TestAllowed(t *testing.T) {
    valid := []Event{{"evaluation",true},{"risk",true},{"human",true}}
    if !allowed(valid) { t.Fatal("valid sequence denied") }
    if allowed(valid[:2]) { t.Fatal("missing gate accepted") }
    for _, gate := range []string{"evaluation","risk","human"} {
        if allowed(append(append([]Event{},valid...),Event{gate,false})) { t.Fatal("rejection accepted") }
    }
    if allowed(nil) { t.Fatal("empty sequence accepted") }
}
