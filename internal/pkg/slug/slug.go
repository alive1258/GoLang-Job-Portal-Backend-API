package slug

import (
	"fmt"
	"time"

	"github.com/gosimple/slug"
)

func Generate(text string) string {
	return slug.Make(text)
}

func GenerateUnique(text string) string {
	base := slug.Make(text)
	timestamp := time.Now().UnixNano()
	return fmt.Sprintf("%s-%d", base, timestamp)
}