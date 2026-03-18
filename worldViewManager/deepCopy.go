package worldViewManager

func DeepCopyWorldView(worldView WorldView) WorldView {
	copiedWorldView := WorldView{
		ID:             worldView.ID,
		HallRequests:   make([][2]RequestMessage, len(worldView.HallRequests)),
		ElevStatusList: make(map[string]ElevatorStatus),
	}

	for floor := range worldView.HallRequests {
		for button := 0; button < 2; button++ {
			copiedWorldView.HallRequests[floor][button] = deepCopyRequestMessage(worldView.HallRequests[floor][button])
		}
	}

	for id, status := range worldView.ElevStatusList {
		copiedWorldView.ElevStatusList[id] = deepCopyElevatorStatus(status)
	}

	return copiedWorldView
}

func deepCopyElevatorStatus(elevatorStatus ElevatorStatus) ElevatorStatus {
	copiedElevatorStatus := ElevatorStatus{
		Elevator:    elevatorStatus.Elevator,
		CabRequests: make([]RequestMessage, len(elevatorStatus.CabRequests)),
	}
	for floor, request := range elevatorStatus.CabRequests {
		copiedElevatorStatus.CabRequests[floor] = deepCopyRequestMessage(request)
	}

	return copiedElevatorStatus
}

func deepCopyRequestMessage(requestMessage RequestMessage) RequestMessage {
	copiedRequestMessage := RequestMessage{
		State:   requestMessage.State,
		AckList: make(map[string]bool),
	}

	for id, ack := range requestMessage.AckList {
		copiedRequestMessage.AckList[id] = ack
	}

	return copiedRequestMessage
}
