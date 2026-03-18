Elevator Project
======================

The project is developed by
```
Ingeborg Natvig Løvseth
Jenny Sophie Berntsen
Kaisa Gurine Antonsen
```
---
## Project overview
This project presents a distributed elevator control system in Go, as part of the TTK4145 Real-Time Programming course at NTNU. The software is implemented for controlling *n* elevators working in parallel across *m* floors. Our system is based on a peer-to-peer network topology, where each elevator operates as an independent node with equal responsibility. Communication between elevators uses UDP broadcasting.

---
## How to run the program
Set up the elevator server using `elevatorserver --port=<20000+id>`

The code is runnable with `go run main.go -id=<0-n> -port=<20000+id>`

Each elevator needs to have a unique ID and port.

---
## Project structure
The program consists of the following modules:

- **[`elevio`](elevio)**: Hardware I/O interface for elevator control (motor, buttons, lights, sensors)
- **[`hallRequestAssigner`](hallRequestAssigner)**: Deterministic cost function that assigns hall requests to the optimal elevator
- **[`network`](network)**: Handles UDP broadcast and peer discovery between elevators
- **[`singleElevator`](singleElevator)**: Finite state machine for individual elevator state management and request handling
- **[`worldViewManager`](worldViewManager)**: Maintains a consistent shared view of all elevator states and orders across the peer-to-peer network