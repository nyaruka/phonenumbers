package phonenumbers

import "testing"

// benchNumbers are parsed once: national and international inputs from
// several regions, valid and invalid, including +1 numbers that walk the
// NANPA region list.
func benchNumbers(b *testing.B) []*PhoneNumber {
	b.Helper()
	inputs := []struct{ number, region string }{
		{"+1 650 253 0000", ""}, {"+1 416 555 0123", ""}, {"(202) 555-0100", "US"},
		{"020 7946 0958", "GB"}, {"030 1234567", "DE"}, {"01 42 68 53 00", "FR"},
		{"06 12 34 56 78", "FR"}, {"+33 1 42 68 53 00", ""}, {"+91 98765 43210", ""},
		{"+55 11 91234 5678", ""}, {"03-1234567", "IL"}, {"12345", "US"},
		{"+1 555 000 0000", ""}, {"0000 000000", "GB"},
	}
	nums := make([]*PhoneNumber, 0, len(inputs))
	for _, in := range inputs {
		num, err := Parse(in.number, in.region)
		if err != nil {
			b.Fatalf("Parse(%q, %q): %v", in.number, in.region, err)
		}
		nums = append(nums, num)
	}
	return nums
}

func BenchmarkIsValidNumber(b *testing.B) {
	nums := benchNumbers(b)
	b.ReportAllocs()
	for b.Loop() {
		for _, num := range nums {
			IsValidNumber(num)
		}
	}
}

func BenchmarkGetNumberType(b *testing.B) {
	nums := benchNumbers(b)
	b.ReportAllocs()
	for b.Loop() {
		for _, num := range nums {
			GetNumberType(num)
		}
	}
}
