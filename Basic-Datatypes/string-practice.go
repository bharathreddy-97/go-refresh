package datatypes

import (
	"fmt"
	"strings"
)

func StringPractise() {
	//string is just immutable sequence of bytes. Internally it has pointer to bytes and len(no capacity since there is no chance of growth)
	var str = "abc"
	//Can be converted to bytes normally
	b := []byte(str)
	//Can be converted back
	str = string(b)

	// strings are generally thread/go-routine safe for sharing

	appendingStrings("abcd", "efgh")
	findingSubstringIndex("abcdefcdefgrcdwecdrcd", "cd")
}

func appendingStrings(str1 string, str2 string) {
	// strings are immutable and cannot be changed but two strings can be added and assigned to new string
	concatString := str1 + str2

	// But adding directly like above can be costlier and using strings.Builder can be less costly. This is used when appending
	// multiple values in loop.
	builder := strings.Builder{}
	builder.WriteString(str1)
	builder.WriteString(str2)
	builder.WriteString("some more")

	concatString = builder.String()
	fmt.Println("Concat string ", concatString)
}

func findingSubstringIndex(mainString string, substring string) {
	firstIndex := strings.Index(mainString, substring)
	fmt.Println("First instance of substring found at ", firstIndex)

	lastIndex := strings.LastIndex(mainString, substring)
	fmt.Println("Last instance of substring found at ", lastIndex)
}

//func reversingString(str string) string {}

func readFromReaderWhole() {}

func readFromReaderBitByBit() {}
