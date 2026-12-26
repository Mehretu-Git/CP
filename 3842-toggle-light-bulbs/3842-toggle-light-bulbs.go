func toggleLightBulbs(bulbs []int) []int {
    bulbToCondition := make(map[int]bool)
    var ans []int
    for i:=0; i<len(bulbs); i++{
        _, exists := bulbToCondition[bulbs[i]]
        if exists && bulbToCondition[bulbs[i]] == true{
            bulbToCondition[bulbs[i]] = false
        } else {
            bulbToCondition[bulbs[i]] = true
        }
    }
    for i:=0; i<len(bulbs); i++{
        exists := slices.Contains(ans, bulbs[i])
        if bulbToCondition[bulbs[i]] == true && !exists{
            ans = append(ans, bulbs[i])
        } else {
            continue
        }
    }
    slices.Sort(ans)
    return ans
}