package cjtyper

import "strings"

var letterMap = map[rune]rune{
	'a': '日', 'b': '月', 'c': '金', 'd': '木', 'e': '水', 'f': '火', 'g': '土',
	'日': '日', '月': '月', '金': '金', '木': '木', '水': '水', '火': '火', '土': '土',

	'h': '竹', 'i': '戈', 'j': '十', 'k': '大', 'l': '中', 'm': '一', 'n': '弓',
	'竹': '竹', '戈': '戈', '十': '十', '大': '大', '中': '中', '一': '一', '弓': '弓',

	'o': '人', 'p': '心', 'q': '手', 'r': '口',
	'人': '人', '心': '心', '手': '手', '口': '口',

	's': '尸', 't': '廿', 'u': '山', 'v': '女', 'w': '田', 'x': '難', 'y': '卜',
	'尸': '尸', '廿': '廿', '山': '山', '女': '女', '田': '田', '難': '難', '卜': '卜',
}

// TODO: derive from letterMap instead
var revLetterMap = map[rune]rune{
	'日': 'a', '月': 'b', '金': 'c', '木': 'd', '水': 'e', '火': 'f', '土': 'g',
	'竹': 'h', '戈': 'i', '十': 'j', '大': 'k', '中': 'l', '一': 'm', '弓': 'n',
	'人': 'o', '心': 'p', '手': 'q', '口': 'r',
	'尸': 's', '廿': 't', '山': 'u', '女': 'v', '田': 'w', '難': 'x', '卜': 'y',
}

func ToLetter(alpha rune) (rune, bool) {
	letter, ok := letterMap[alpha]
	return letter, ok
}

func ToLetters(alphas string) string {
	letters := make([]string, 0, len(alphas))
	for _, alpha := range alphas {
		if letter, ok := ToLetter(alpha); ok {
			letters = append(letters, string(letter))
		}
	}
	return strings.Join(letters, "")
}

func ToKey(letter rune) (rune, bool) {
	key, ok := revLetterMap[letter]
	return key, ok
}

func ToKeys(letters string) string {
	keys := make([]string, 0, len(letters))
	for _, letter := range []rune(letters) {
		if alpha, ok := ToKey(letter); ok {
			keys = append(keys, string(alpha))
		}
	}
	return strings.Join(keys, "")
}
