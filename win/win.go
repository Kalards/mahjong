package win

import (
	"github.com/fwhappy/mahjong/card"
)

const tileTypeCount = card.MAHJONG_FLOWER4 + 1

// CanWin 判断当前牌型是否是胡牌牌型(7对或4A+2B)
// 需要根据手牌和明牌去判断是否胡牌
func CanWin(handCards, showCards []int) bool {
	if len(handCards) == 0 {
		return false
	}

	counts := make([]int, tileTypeCount)
	uniqueTiles := make([]int, 0, len(handCards))
	for _, tile := range handCards {
		if tile < 0 || tile >= tileTypeCount {
			continue
		}
		if counts[tile] == 0 {
			uniqueTiles = append(uniqueTiles, tile)
		}
		counts[tile]++
	}

	pairTiles := make([]int, 0, len(uniqueTiles))
	pairCount := 0
	for _, tile := range uniqueTiles {
		cnt := counts[tile]
		pairCount += cnt / 2
		if cnt >= 2 {
			pairTiles = append(pairTiles, tile)
		}
	}
	if pairCount == 0 {
		return false
	}

	if pairCount == 7 {
		return true
	}

	if pairCount == 5 &&
		len(showCards) == 3 &&
		showCards[0] == showCards[1] && showCards[0] == showCards[2] {
		tile := showCards[0]
		if tile >= 0 && tile < tileTypeCount && counts[tile] > 0 {
			return true
		}
	}

	for _, tile := range pairTiles {
		counts[tile] -= 2
		if canFormAllMelds(counts, 0) {
			counts[tile] += 2
			return true
		}
		counts[tile] += 2
	}

	return false
}

func canFormAllMelds(counts []int, start int) bool {
	for start < len(counts) && counts[start] == 0 {
		start++
	}
	if start >= len(counts) {
		return true
	}

	if counts[start] >= 3 {
		counts[start] -= 3
		if canFormAllMelds(counts, start) {
			counts[start] += 3
			return true
		}
		counts[start] += 3
	}

	if card.IsSuit(start) && start+2 < len(counts) &&
		counts[start+1] > 0 && counts[start+2] > 0 {
		counts[start]--
		counts[start+1]--
		counts[start+2]--
		if canFormAllMelds(counts, start) {
			counts[start]++
			counts[start+1]++
			counts[start+2]++
			return true
		}
		counts[start]++
		counts[start+1]++
		counts[start+2]++
	}

	return false
}

// FindPairPos 找出所有对牌的位置
// 传入的牌需要是已排序的
func FindPairPos(sortedCards []int) []int {
	var pos = []int{}
	length := len(sortedCards) - 1
	for i := 0; i < length; i++ {
		if sortedCards[i] == sortedCards[i+1] {
			pos = append(pos, i)
			i++
		}
	}
	return pos
}

// RemovePair 从已排序的牌中，移除一对
func RemovePair(sortedCards []int, pos int) []int {
	remainCards := make([]int, 0, len(sortedCards)-2)
	remainCards = append(remainCards, sortedCards[:pos]...)
	remainCards = append(remainCards, sortedCards[pos+2:]...)
	return remainCards
}

// IsAllSequenceOrTriplet 是否全部顺或者刻
// 传入的牌需要是已排序的
func IsAllSequenceOrTriplet(sortedCards []int) bool {
	cardsLen := len(sortedCards)
	for i := 0; i < cardsLen/3; i++ {
		find := FindAndRemoveTriplet(&sortedCards)
		if !find {
			find = FindAndRemoveSequence(&sortedCards)
		}
		if !find {
			return false
		}
	}
	return len(sortedCards) == 0
}

// FindAndRemoveTriplet 从已排序的[]int中移除排头的刻子
func FindAndRemoveTriplet(sortedCards *[]int) bool {
	v := *sortedCards
	if len(v) < 3 {
		return false
	}
	if IsTriplet(v[0], v[1], v[2]) {
		*sortedCards = v[3:]
		return true
	}
	return false
}

// FindAndRemoveSequence 从已排序的[]int中移除排头的顺子
func FindAndRemoveSequence(sortedCards *[]int) bool {
	v := *sortedCards
	if len(v) < 3 {
		return false
	}

	first := v[0]
	if !card.IsSuit(first) {
		return false
	}

	idx1, idx2 := -1, -1
	for i := 1; i < len(v); i++ {
		switch v[i] {
		case first + 1:
			if idx1 == -1 {
				idx1 = i
			}
		case first + 2:
			if idx2 == -1 {
				idx2 = i
			}
		}
		if idx1 != -1 && idx2 != -1 {
			break
		}
	}
	if idx1 == -1 || idx2 == -1 {
		return false
	}

	v = append(v[:idx2], v[idx2+1:]...)
	v = append(v[:idx1], v[idx1+1:]...)
	v = v[1:]
	*sortedCards = v
	return true
}

// IsSequence 是否顺子
// 传入的牌必须是已排序的
// 非万、筒、条肯定不是顺
func IsSequence(tileA, tileB, tileC int) bool {
	if !card.IsSuit(tileA) || !card.IsSuit(tileB) || !card.IsSuit(tileC) {
		return false
	}
	if tileB == tileA+1 && tileC == tileB+1 {
		return true
	}
	return false
}

// IsTriplet 是否刻子
func IsTriplet(tileA, tileB, tileC int) bool {
	if tileB == tileA && tileC == tileB {
		return true
	}
	return false
}

// FindSequenceOrTripletCnt 找出当前牌中所有刻和顺的数量
// 返回数量和抽完剩余的牌
func FindSequenceOrTripletCnt(sortedCards []int) (int, []int) {
	var cnt = 0
	var remain = []int{}
	for {
		if len(sortedCards) <= 2 {
			remain = append(remain, sortedCards...)
			break
		}
		find := FindAndRemoveTriplet(&sortedCards)
		if !find {
			find = FindAndRemoveSequence(&sortedCards)
		}
		if find {
			cnt++
		} else {
			remain = append(remain, sortedCards[0])
			sortedCards = sortedCards[1:]
		}
	}
	return cnt, remain
}
