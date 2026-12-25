package dataset

import "github.com/yang-qihang/bupt-data-structure/lab6_search/searchlab/internal/hashtable"

// Scientists returns a fresh copy of the 30-name demonstration dataset.
// Keys are pinyin of Chinese transliterations, not the original English names.
func Scientists() []hashtable.Record {
	return []hashtable.Record{
		{Name: "阿兰·图灵", Pinyin: "a lan tu ling"},
		{Name: "约翰·冯·诺依曼", Pinyin: "yue han feng nuo yi man"},
		{Name: "查尔斯·巴贝奇", Pinyin: "cha er si ba bei qi"},
		{Name: "埃达·洛夫莱斯", Pinyin: "ai da luo fu lai si"},
		{Name: "克劳德·香农", Pinyin: "ke lao de xiang nong"},
		{Name: "乔治·布尔", Pinyin: "qiao zhi bu er"},
		{Name: "阿隆佐·丘奇", Pinyin: "a long zuo qiu qi"},
		{Name: "格蕾丝·霍珀", Pinyin: "ge lei si huo po"},
		{Name: "约翰·巴科斯", Pinyin: "yue han ba ke si"},
		{Name: "约翰·麦卡锡", Pinyin: "yue han mai ka xi"},
		{Name: "马文·明斯基", Pinyin: "ma wen ming si ji"},
		{Name: "艾兹赫尔·戴克斯特拉", Pinyin: "ai zi he er dai ke si te la"},
		{Name: "唐纳德·克努特", Pinyin: "tang na de ke nu te"},
		{Name: "尼克劳斯·维尔特", Pinyin: "ni ke lao si wei er te"},
		{Name: "艾伦·凯", Pinyin: "ai lun kai"},
		{Name: "丹尼斯·里奇", Pinyin: "dan ni si li qi"},
		{Name: "肯·汤普森", Pinyin: "ken tang pu sen"},
		{Name: "巴特勒·兰普森", Pinyin: "ba te le lan pu sen"},
		{Name: "芭芭拉·利斯科夫", Pinyin: "ba ba la li si ke fu"},
		{Name: "弗朗西丝·艾伦", Pinyin: "fu lang xi si ai lun"},
		{Name: "罗宾·米尔纳", Pinyin: "luo bin mi er na"},
		{Name: "托尼·霍尔", Pinyin: "tuo ni huo er"},
		{Name: "莱斯利·兰波特", Pinyin: "lai si li lan bo te"},
		{Name: "莱斯利·瓦利安特", Pinyin: "lai si li wa li an te"},
		{Name: "理查德·卡普", Pinyin: "li cha de ka pu"},
		{Name: "罗伯特·塔扬", Pinyin: "luo bo te ta yang"},
		{Name: "约翰·霍普克罗夫特", Pinyin: "yue han huo pu ke luo fu te"},
		{Name: "蒂姆·伯纳斯·李", Pinyin: "di mu bo na si li"},
		{Name: "温顿·瑟夫", Pinyin: "wen dun se fu"},
		{Name: "罗伯特·卡恩", Pinyin: "luo bo te ka en"},
	}
}
