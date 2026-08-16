# review-sentiment

电商评论属性级情感分析 CLI（纯词典 + 规则引擎，无机器学习）。

## 功能

读取评论 TSV（`review_id<TAB>text`）、情感词典（`#sentiment` / `#negation` / `#intensifier` 三节）、属性同义词表（`属性: 同义词...`），对每条评论：

- 按 `。！？!?` 分句；
- 句内情感词计分：基础分 × 程度副词倍率（前 6 个字符窗口内最长匹配），窗口内含否定词则翻转极性；
- 非零分句子中出现的属性（含同义词）记一次命中；
- 输出每条评论整体极性（positive / negative / neutral，阈值 ±0.5）与属性命中，汇总各属性提及次数与平均分，并列出 Top 抱怨属性（平均分最负者）。

## 用法

```sh
review-sentiment -reviews example/reviews.tsv -lexicon example/lexicon.csv -aspects example/aspects.txt
```

缺任一 flag 打印用法并 exit 2；文件缺失或格式非法 exit 1。

## 词典格式

```
#sentiment
好,1
差,-2
#negation
不
#intensifier
非常,1.5
```
