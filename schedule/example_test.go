package schedule_test

import (
	"fmt"
	"time"

	"github.com/tiyee/gokit/schedule"
)

func ExampleScheduler_RunAt() {
	s := schedule.New()
	s.Start()
	defer s.Stop()

	done := make(chan struct{})
	err := s.RunAt("reminder", "提醒", time.Now(), func() {
		fmt.Println("提醒时间到了")
		close(done)
	})
	if err != nil {
		panic(err)
	}
	<-done
	// Output: 提醒时间到了
}
