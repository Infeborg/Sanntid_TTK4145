package singleElevator

import (
	"TTK4145_HEIS/elevio"
	"fmt"
	"time"
)

func initElevator(floorCh <-chan int) Elevator {
	if elevio.GetFloor() == -1 {
		elevio.SetMotorDirection(elevio.MDDown)
	}

	floor := <-floorCh
	elevio.SetMotorDirection(elevio.MDStop)
	elevio.SetFloorIndicator(floor)

	return Elevator{
		Floor:       floor,
		Direction:   elevio.MDStop,
		Unavailable: false,
		Behaviour:   EBIdle,
	}
}

func SingleElevatorFSM(
	requestsCh <-chan Requests,
	floorCh <-chan int,
	obstructionCh <-chan bool,
	requestsCompletedCh chan<- elevio.ButtonEvent,
	elevStateCh chan<- Elevator,
) {
	elevator := initElevator(floorCh)
	elevStateCh <- elevator

	var newRequests Requests
	obstructed := false

	doorTimer := time.NewTimer(0)
	<-doorTimer.C

	motorStopTimer := time.NewTimer(0)
	<-motorStopTimer.C

	for {
		select {
		case newRequests = <-requestsCh:
			if elevator.Behaviour == EBIdle {
				executeDecision(&elevator, &newRequests, doorTimer, requestsCompletedCh, motorStopTimer)
				elevStateCh <- elevator
			}

		case arrivedAtFloor := <-floorCh:
			elevator.Floor = arrivedAtFloor
			elevio.SetFloorIndicator(arrivedAtFloor)

			if elevator.Unavailable {
				if obstructed {
					elevator.Unavailable = true
				} else {
					elevator.Unavailable = false
				}
			}

			if elevator.Behaviour == EBMoving {
				if requestsShouldStop(elevator, newRequests) {
					motorStopTimer.Stop()
					elevio.SetMotorDirection(elevio.MDStop)
					elevio.SetDoorOpenLamp(true)
					requestsClearAtCurrentFloor(elevator, newRequests, requestsCompletedCh)
					if requestsChangedDirection(elevator, newRequests) {
						doorTimer.Reset(doorOpenDuration)
					}

					doorTimer.Reset(doorOpenDuration)
					elevator.Behaviour = EBDoorOpen
				} else {
					motorStopTimer.Reset(motorStopTimeout)
				}
			}
			elevStateCh <- elevator

		case obstructed = <-obstructionCh:
			elevator.Unavailable = obstructed
			elevStateCh <- elevator
			if obstructed {
				if elevator.Behaviour == EBDoorOpen {
					doorTimer.Reset(doorOpenDuration)
				}
			} else {
				if elevator.Behaviour == EBDoorOpen {
					doorTimer.Reset(doorOpenDuration)
				}
			}

		case <-motorStopTimer.C:
			if elevator.Behaviour == EBMoving && !elevator.Unavailable {
				fmt.Printf("[FSM] Motorstop detected\n")
				elevator.Unavailable = true
				elevStateCh <- elevator
			}

		case <-doorTimer.C:
			if elevator.Behaviour == EBDoorOpen {
				if obstructed {
					doorTimer.Reset(doorOpenDuration)
				} else {
					executeDecision(&elevator, &newRequests, doorTimer, requestsCompletedCh, motorStopTimer)
					elevStateCh <- elevator
				}
			}
		}
	}
}

func executeDecision(
	elevator *Elevator,
	requests *Requests,
	doorTimer *time.Timer,
	requestsCompletedCh chan<- elevio.ButtonEvent,
	motorStopTimer *time.Timer,
) {
	pair := requestsChooseDirection(*elevator, *requests)
	elevator.Direction = pair.direction
	elevator.Behaviour = pair.behaviour

	switch pair.behaviour {
	case EBDoorOpen:
		elevio.SetDoorOpenLamp(true)
		doorTimer.Reset(doorOpenDuration)
		requestsClearAtCurrentFloor(*elevator, *requests, requestsCompletedCh)

	case EBMoving:
		elevio.SetDoorOpenLamp(false)
		elevio.SetMotorDirection(elevator.Direction)
		motorStopTimer.Reset(motorStopTimeout)

	case EBIdle:
		elevio.SetDoorOpenLamp(false)
		elevio.SetMotorDirection(elevio.MDStop)
	}
}
