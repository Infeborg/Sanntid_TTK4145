package worldViewManager

import (
	"TTK4145_HEIS/elevio"
	"TTK4145_HEIS/hallRequestAssigner"
	"TTK4145_HEIS/singleElevator"
)

func runCostFunction(localWorldView WorldView, alivePeers []string) map[string][][2]bool {
	operablePeers := findOperablePeers(localWorldView, alivePeers)
	if len(operablePeers) == 0 {
		return make(map[string][][2]bool)
	}

	costFunctionInput := buildCostFunctionInput(localWorldView, alivePeers)
	return hallRequestAssigner.AssignHallRequests(costFunctionInput)
}

func buildCostFunctionInput(localWorldView WorldView, alivePeers []string) hallRequestAssigner.HRAInput {
	operablePeers := findOperablePeers(localWorldView, alivePeers)

	hallRequests := make([][2]bool, singleElevator.ElevNumberFloors)
	for floor := 0; floor < singleElevator.ElevNumberFloors; floor++ {
		hallRequests[floor][0] = localWorldView.HallRequests[floor][0].State == rsConfirmed
		hallRequests[floor][1] = localWorldView.HallRequests[floor][1].State == rsConfirmed
	}

	states := make(map[string]hallRequestAssigner.HRAElevState)
	for _, id := range operablePeers {
		elevStatus := localWorldView.ElevStatusList[id]
		cabRequests := make([]bool, singleElevator.ElevNumberFloors)
		for floor, request := range elevStatus.CabRequests {
			cabRequests[floor] = request.State == rsConfirmed
		}
		states[id] = hallRequestAssigner.HRAElevState{
			Behavior:    behaviourToString(elevStatus.Elevator.Behaviour),
			Floor:       elevStatus.Elevator.Floor,
			Direction:   directionToString(elevStatus.Elevator.Direction),
			CabRequests: cabRequests,
		}
	}

	return hallRequestAssigner.HRAInput{
		HallRequests: hallRequests,
		States:       states,
	}
}

func findOperablePeers(localWorldView WorldView, alivePeers []string) []string {
	peersToCheck := alivePeers
	if isOffline(alivePeers) {
		peersToCheck = []string{localWorldView.ID}
	}

	operablePeers := make([]string, 0)
	for _, id := range peersToCheck {
		elevStatus, exists := localWorldView.ElevStatusList[id]
		if !exists || elevStatus.Elevator.Unavailable {
			continue
		}
		operablePeers = append(operablePeers, id)
	}
	return operablePeers
}

func behaviourToString(behavior singleElevator.ElevatorBehavior) string {
	switch behavior {
	case singleElevator.EBIdle:
		return "idle"
	case singleElevator.EBDoorOpen:
		return "doorOpen"
	case singleElevator.EBMoving:
		return "moving"
	default:
		return "undefined"
	}
}

func directionToString(md elevio.MotorDirection) string {
	switch md {
	case elevio.MDUp:
		return "up"
	case elevio.MDDown:
		return "down"
	case elevio.MDStop:
		return "stop"
	default:
		return "undefined"
	}
}
