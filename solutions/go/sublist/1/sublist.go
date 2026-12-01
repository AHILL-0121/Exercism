package sublist

func Sublist(l1, l2 []int) Relation {
	switch {
	case len(l1) == len(l2) && contains(l1, l2):
		return RelationEqual
	case len(l1) < len(l2) && contains(l2, l1):
		return RelationSublist
	case len(l1) > len(l2) && contains(l1, l2):
		return RelationSuperlist
	default:
		return RelationUnequal
	}
}

func contains(big, sub []int) bool {
	if len(sub) == 0 {
		return true
	}
	for i := 0; i+len(sub) <= len(big); i++ {
		match := true
		for j := range sub {
			if big[i+j] != sub[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}