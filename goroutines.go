

func processThings(items []string) {

	wg := new(sync.WaitGroup)
	for _, item := range items {
		wg.Go(func() {
			// call to new wg.Go()
			fmt.Println("Processing item: ", item)
			time.Sleep(50 * time.Millisecond)
		})
	}

	wg.Wait()
}
