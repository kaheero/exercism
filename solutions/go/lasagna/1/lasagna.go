package lasagna

const OvenTime = 40

func RemainingOvenTime(usedTime int) int {
    return OvenTime - usedTime
}
func PreparationTime(layers int) int {
    return layers * 2
}
func ElapsedTime(layers int, time int) int {
    return PreparationTime(layers) + time
}
