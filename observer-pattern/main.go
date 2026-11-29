package main

func main() {
	// Create a new stockMonitor object
	stockMonitor := &StockMonitor{
		ticker: "R",
		price:  0.00,
	}

	observerA := &StockObserver{
		name: "Observer A",
	}
	observerB := &StockObserver{
		name: "Observer B",
	}

	// Attach our Observers to the stockMonitor
	stockMonitor.Attach(observerA)
	stockMonitor.Attach(observerB)

	// Start the stockMonitor
	stockMonitor.Notify()

	// Change the price of the stockMonitor
	stockMonitor.SetPrice(500.00)

	// Detach an Observer from the stockMonitor
	stockMonitor.Detach(observerA)

	// Change the price of the stockMonitor
	stockMonitor.SetPrice(528.00)
}
