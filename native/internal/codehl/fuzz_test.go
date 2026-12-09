package codehl

import "testing"

func FuzzDetect(f *testing.F) {
	f.Add("func main() {\n\tfmt.Println(1)\n}")
	f.Add("SELECT * FROM t WHERE a = '")
	f.Add("{\"a\": [1, 2")
	f.Fuzz(func(t *testing.T, s string) { Label(Detect(s)) })
}
