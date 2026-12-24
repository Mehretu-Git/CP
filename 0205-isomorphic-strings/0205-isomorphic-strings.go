func isIsomorphic(s string, t string) bool {
    //if the length of the two strings is different return false
    if len(s) != len(t) {
        return false
    }
    //Create two maps to map characters of s to characters of t and the vice versa
    sToT := make(map[byte]byte)
    tToS := make(map[byte]byte)
    //INSIDE LOOP(n times, for n is len(s))...
    for i := 0; i<len(s); i++ {
        //create new variables to store the current character at the loops index
        charS, charT := s[i], t[i]
        //CONDITION(if a character is already mapped) return false (in both ways)
        mappedT, exists := sToT[charS]
        if exists && mappedT != charT {
			return false
		}
        mappedS, exists := tToS[charT]
        if exists && mappedS != charS {
            return false
        }
        //EXIT condition
        //Continue to build both maps
        sToT[charS] = charT
        tToS[charT] = charS
        //EXIT LOOP
    }
    //return true
    return true
}