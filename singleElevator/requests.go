package singleElevator

import (
	"TTK4145_HEIS/elevio"
)

type Requests [ElevNumberFloors][ElevNumberButtons]bool

type directionBehaviourPair struct {
	direction elevio.MotorDirection
	behaviour ElevatorBehavior
}

func requestsAbove(elevator Elevator, request Requests) bool {
	for floor := elevator.Floor + 1; floor < ElevNumberFloors; floor++ {
		for button := 0; button < ElevNumberButtons; button++ {
			if request[floor][button] != false {
				return true
			}
		}
	}
	return false
}

func requestsBelow(elevator Elevator, request Requests) bool {
	for floor := 0; floor < elevator.Floor; floor++ {
		for button := 0; button < ElevNumberButtons; button++ {
			if request[floor][button] != false {
				return true
			}
		}
	}
	return false
}

func requestsHere(elevator Elevator, request Requests) bool {
	for button := 0; button < ElevNumberButtons; button++ {
		if request[elevator.Floor][button] != false {
			return true
		}
	}
	return false
}

func requestsChooseDirection(elevator Elevator, request Requests) directionBehaviourPair {

	switch elevator.Direction {

	case elevio.MDUp:
		if requestsAbove(elevator, request) {
			return directionBehaviourPair{elevio.MDUp, EBMoving}
		} else if requestsHere(elevator, request) {
			return directionBehaviourPair{elevio.MDDown, EBDoorOpen}
		} else if requestsBelow(elevator, request) {
			return directionBehaviourPair{elevio.MDDown, EBMoving}
		} else {
			return directionBehaviourPair{elevio.MDStop, EBIdle}
		}

	case elevio.MDDown:
		if requestsBelow(elevator, request) {
			return directionBehaviourPair{elevio.MDDown, EBMoving}
		} else if requestsHere(elevator, request) {
			return directionBehaviourPair{elevio.MDUp, EBDoorOpen}
		} else if requestsAbove(elevator, request) {
			return directionBehaviourPair{elevio.MDUp, EBMoving}
		} else {
			return directionBehaviourPair{elevio.MDStop, EBIdle}
		}

	case elevio.MDStop:
		if requestsHere(elevator, request) {
			return directionBehaviourPair{elevio.MDStop, EBDoorOpen}
		} else if requestsAbove(elevator, request) {
			return directionBehaviourPair{elevio.MDUp, EBMoving}
		} else if requestsBelow(elevator, request) {
			return directionBehaviourPair{elevio.MDDown, EBMoving}
		} else {
			return directionBehaviourPair{elevio.MDStop, EBIdle}
		}

	default:
		return directionBehaviourPair{elevio.MDStop, EBIdle}
	}
}

func requestsShouldStop(elevator Elevator, request Requests) bool {

	switch elevator.Direction {

	case elevio.MDDown:
		return request[elevator.Floor][elevio.BtHallDown] != false ||
			request[elevator.Floor][elevio.BtCab] != false ||
			!requestsBelow(elevator, request)

	case elevio.MDUp:
		return request[elevator.Floor][elevio.BtHallUp] != false ||
			request[elevator.Floor][elevio.BtCab] != false ||
			!requestsAbove(elevator, request)

	case elevio.MDStop:
		fallthrough

	default:
		return true
	}
}

func requestsClearAtCurrentFloor(elevator Elevator, request Requests, requestsCompletedCh chan<- elevio.ButtonEvent) {

	if request[elevator.Floor][elevio.BtCab] {
		requestsCompletedCh <- elevio.ButtonEvent{Floor: elevator.Floor, Button: elevio.BtCab}
	}

	switch elevator.Direction {

	case elevio.MDUp:
		if !requestsAbove(elevator, request) && !request[elevator.Floor][elevio.BtHallUp] && request[elevator.Floor][elevio.BtHallDown] {
			requestsCompletedCh <- elevio.ButtonEvent{Floor: elevator.Floor, Button: elevio.BtHallDown}
		} else if request[elevator.Floor][elevio.BtHallUp] {
			requestsCompletedCh <- elevio.ButtonEvent{Floor: elevator.Floor, Button: elevio.BtHallUp}
		}

	case elevio.MDDown:
		if !requestsBelow(elevator, request) && !request[elevator.Floor][elevio.BtHallDown] && request[elevator.Floor][elevio.BtHallUp] {
			requestsCompletedCh <- elevio.ButtonEvent{Floor: elevator.Floor, Button: elevio.BtHallUp}
		} else if request[elevator.Floor][elevio.BtHallDown] {
			requestsCompletedCh <- elevio.ButtonEvent{Floor: elevator.Floor, Button: elevio.BtHallDown}
		}

	case elevio.MDStop:
		if !requestsAbove(elevator, request) && !requestsBelow(elevator, request) {
			if request[elevator.Floor][elevio.BtHallUp] {
				requestsCompletedCh <- elevio.ButtonEvent{Floor: elevator.Floor, Button: elevio.BtHallUp}
			}
			if request[elevator.Floor][elevio.BtHallDown] {
				requestsCompletedCh <- elevio.ButtonEvent{Floor: elevator.Floor, Button: elevio.BtHallDown}
			}
		} else {
			if requestsAbove(elevator, request) && request[elevator.Floor][elevio.BtHallUp] {
				requestsCompletedCh <- elevio.ButtonEvent{Floor: elevator.Floor, Button: elevio.BtHallUp}
			}
			if requestsBelow(elevator, request) && request[elevator.Floor][elevio.BtHallDown] {
				requestsCompletedCh <- elevio.ButtonEvent{Floor: elevator.Floor, Button: elevio.BtHallDown}
			}
		}
	}
}

func requestsChangedDirection(elevator Elevator, request Requests) bool {

	switch elevator.Direction {

	case elevio.MDUp:
		return !requestsAbove(elevator, request) && !request[elevator.Floor][elevio.BtHallUp]

	case elevio.MDDown:
		return !requestsBelow(elevator, request) && !request[elevator.Floor][elevio.BtHallDown]
	}
	
	return false
}
