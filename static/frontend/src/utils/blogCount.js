// 与后端 countWords / readingMinutes 对齐的字数统计：
// 汉字按字计，连续英文/数字算一个词，其余字符只分词不计数。

const HAN = /\p{Script=Han}/u
const WORD_CHAR = /[A-Za-z0-9]/

export function countBlogWords(content) {
  let cjk = 0
  let words = 0
  let inWord = false
  for (const ch of String(content || '')) {
    if (HAN.test(ch)) {
      cjk += 1
      inWord = false
    } else if (WORD_CHAR.test(ch)) {
      if (!inWord) {
        words += 1
        inWord = true
      }
    } else {
      inWord = false
    }
  }
  return cjk + words
}

export function readingMinutes(words) {
  return Math.max(1, Math.floor((Number(words) || 0) / 400))
}
