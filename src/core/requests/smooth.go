package requests

func Smooth[T any](channels []T) [][]T {
	const step = 45 // changed from 50 to add a little bit of wiggle room for other requests that may be sent to the Discord API, preventing rate limits from being hit
	smoothed := make([][]T, 0, len(channels)/step+1)
	for i := 0; i < len(channels); i += step {
		end := i + step
		if end > len(channels) {
			end = len(channels)
		}
		smoothed = append(smoothed, channels[i:end])
	}
	return smoothed
}
