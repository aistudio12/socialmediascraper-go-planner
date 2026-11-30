package socialplan_test

import (
	"fmt"

	socialplan "github.com/aistudio12/socialmediascraper-go-planner"
)

func ExampleYouTubeProfile() {
	p, err := socialplan.YouTubeProfile(
		socialplan.YouTubeProfileInput{ChannelID: "UC_SYNTHETIC_EXAMPLE"},
		socialplan.Options{IdempotencyKey: "synthetic-preview-001"},
	)
	if err != nil {
		panic(err)
	}
	fmt.Println(p.OperationID)
	fmt.Println(p.Method)
	fmt.Println(p.URL)
	// Output:
	// youtube_profile
	// GET
	// https://socialmediascraper.org/v1/youtube/profile?channel_id=UC_SYNTHETIC_EXAMPLE
}
