package main

import "ride-sharing/shared/types"

type PreviewTripRequest struct{
	UserID string
	Pickup types.Coordinate
	Destination types.Coordinate
}