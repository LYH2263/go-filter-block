package filterfoot_test
import ("testing"; "github.com/LYH2263/go-filter-block/internal/filterfoot")
func TestFooterRoundTrip(t *testing.T) {
	f := filterfoot.Footer{FilterOffset: 100, FilterLen: 50}
	got := filterfoot.Decode(filterfoot.Encode(f))
	if got.FilterOffset != 100 || got.FilterLen != 50 { t.Fatalf("%+v", got) }
}
