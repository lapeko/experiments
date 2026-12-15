# Подготовка к Go Live Coding Interview

## Цель и формат

- 34 задачи по 10 алгоритмическим паттернам, ориентир 16–20 часов.
- Язык решений: Go. Условия: на английском; обсуждение и проверка на русском.
- Эталон сложности: LeetCode 875 — Koko Eating Bananas (уже решена, в список не входит).
- 8 задач проще эталона, 20 примерно равны ему, 6 немного сложнее. Оценка относительная, а не формальный рейтинг LeetCode.
- Без графов, деревьев, рекурсии, backtracking и динамического программирования.

## Инструкция для нового чата

Используй этот файл как фиксированный план подготовки. Не меняй порядок и состав задач без согласования. Выдавай по одной следующей нерешённой задаче: условие на английском, короткое название папки (snake_case), примеры с входом и выходом, ограничения и готовый Go-шаблон с package main, import "fmt", сигнатурой функции и main с вызовами fmt.Println и ожидаемыми результатами в комментариях. Не раскрывай паттерн, подсказку или решение заранее. Подсказки — только по запросу. После получения кода проверяй корректность, граничные случаи, временную и пространственную сложность. Не придирайся к несущественным стилистическим мелочам; отличай опечатки от логических ошибок. Используй только реальные задачи LeetCode. Паттерны чередуются, сложность постепенно возрастает. Если есть ошибка, объясни её, желательно с контрпримером, и дай возможность исправить самостоятельно. После проверки отмечай прогресс; задачи для повторения записывай отдельно. Не считай задачу решённой только потому, что её условие было выдано.

## Список задач и прогресс

Обозначения: `−` — проще эталона; `=` — примерно того же уровня; `+` — немного сложнее. Ссылка по каждой задаче ведёт на LeetCode. Чекбокс отмечается после успешного решения.

- [x] 01. #1 — [Two Sum](https://leetcode.com/problems/two-sum/) — `−`
- [x] 02. #121 — [Best Time to Buy and Sell Stock](https://leetcode.com/problems/best-time-to-buy-and-sell-stock/) — `−`
- [x] 03. #20 — [Valid Parentheses](https://leetcode.com/problems/valid-parentheses/) — `−`
- [x] 04. #724 — [Find Pivot Index](https://leetcode.com/problems/find-pivot-index/) — `−`
- [x] 05. #167 — [Two Sum II – Input Array Is Sorted](https://leetcode.com/problems/two-sum-ii-input-array-is-sorted/) — `−`
- [x] 06. #242 — [Valid Anagram](https://leetcode.com/problems/valid-anagram/) — `−`
- [x] 07. #35 — [Search Insert Position](https://leetcode.com/problems/search-insert-position/) — `−`
- [x] 08. #122 — [Best Time to Buy and Sell Stock II](https://leetcode.com/problems/best-time-to-buy-and-sell-stock-ii/) — `−`
- [x] 09. #1011 — [Capacity To Ship Packages Within D Days](https://leetcode.com/problems/capacity-to-ship-packages-within-d-days/) — `=`
- [x] 10. #3 — [Longest Substring Without Repeating Characters](https://leetcode.com/problems/longest-substring-without-repeating-characters/) — `=`
- [x] 11. #56 — [Merge Intervals](https://leetcode.com/problems/merge-intervals/) — `=`
- [x] 12. #49 — [Group Anagrams](https://leetcode.com/problems/group-anagrams/) — `=`
- [x] 13. #11 — [Container With Most Water](https://leetcode.com/problems/container-with-most-water/) — `=`
- [x] 14. #209 — [Minimum Size Subarray Sum](https://leetcode.com/problems/minimum-size-subarray-sum/) — `=`
- [x] 15. #34 — [Find First and Last Position of Element in Sorted Array](https://leetcode.com/problems/find-first-and-last-position-of-element-in-sorted-array/) — `=`
- [x] 16. #1283 — [Find the Smallest Divisor Given a Threshold](https://leetcode.com/problems/find-the-smallest-divisor-given-a-threshold/) — `=`
- [x] 17. #150 — [Evaluate Reverse Polish Notation](https://leetcode.com/problems/evaluate-reverse-polish-notation/) — `=`
- [x] 18. #238 — [Product of Array Except Self](https://leetcode.com/problems/product-of-array-except-self/) — `=`
- [x] 19. #1004 — [Max Consecutive Ones III](https://leetcode.com/problems/max-consecutive-ones-iii/) — `=`
- [x] 20. #128 — [Longest Consecutive Sequence](https://leetcode.com/problems/longest-consecutive-sequence/) — `=`
- [ ] 21. #435 — [Non-overlapping Intervals](https://leetcode.com/problems/non-overlapping-intervals/) — `=`
- [ ] 22. #1482 — [Minimum Number of Days to Make m Bouquets](https://leetcode.com/problems/minimum-number-of-days-to-make-m-bouquets/) — `=`
- [ ] 23. #75 — [Sort Colors](https://leetcode.com/problems/sort-colors/) — `=`
- [ ] 24. #567 — [Permutation in String](https://leetcode.com/problems/permutation-in-string/) — `=`
- [ ] 25. #179 — [Largest Number](https://leetcode.com/problems/largest-number/) — `=`
- [ ] 26. #1760 — [Minimum Limit of Balls in a Bag](https://leetcode.com/problems/minimum-limit-of-balls-in-a-bag/) — `=`
- [ ] 27. #881 — [Boats to Save People](https://leetcode.com/problems/boats-to-save-people/) — `=`
- [ ] 28. #134 — [Gas Station](https://leetcode.com/problems/gas-station/) — `=`
- [ ] 29. #33 — [Search in Rotated Sorted Array](https://leetcode.com/problems/search-in-rotated-sorted-array/) — `+`
- [ ] 30. #15 — [3Sum](https://leetcode.com/problems/3sum/) — `+`
- [ ] 31. #57 — [Insert Interval](https://leetcode.com/problems/insert-interval/) — `+`
- [ ] 32. #1552 — [Magnetic Force Between Two Balls](https://leetcode.com/problems/magnetic-force-between-two-balls/) — `+`
- [ ] 33. #560 — [Subarray Sum Equals K](https://leetcode.com/problems/subarray-sum-equals-k/) — `+`
- [ ] 34. #739 — [Daily Temperatures](https://leetcode.com/problems/daily-temperatures/) — `+`

## Паттерны для покрытия

Binary Search; Binary Search on Answer; Hash Map / Hash Set; Two Pointers; Sliding Window; Prefix Sum / Prefix Product; Sorting; Intervals; Greedy (включая Running Minimum / Maximum); Stack. Паттерны пересекаются; не раскрывать принадлежность конкретной задачи заранее.

## Текущий прогресс

- Решено: 20/34 (58,8%).
- Следующая задача: №21 — #435 Non-overlapping Intervals (условие уже выдано, решение ещё не получено).
- Дополнительно решена #1014 Best Sightseeing Pair; в основные 34 задачи не входит.
- Для повторения: #121, #1014 (Running Minimum / Maximum); #724 (границы); #35, #34, #1011 (границы бинарного поиска); #150 (распознавание стека); #238 (оптимизация памяти); #1004 (упрощение окна); #128 (начало последовательности и обход множества).

## Заметки по ошибкам

- #121: не усложнять задачу массивом дельт; хранить текущий минимум и лучший результат.
- #724: проверять крайние индексы и возвращать -1 при отсутствии ответа.
- #35, #34, #1011: понимать возвращаемые границы поиска; проверять выход за границы массива.
- #56: компаратор возвращает 0 при равенстве; slices.Clone для [][]int делает поверхностную копию.
- #1283: округление вверх для положительных целых — (a+b-1)/b.
- #150: подсказка на выбор стека, реализация самостоятельная.
- #238: самостоятельно решена за O(n) времени и памяти; оптимизация до O(1) дополнительной памяти требует повторения.
- #1004: расширить окно, восстановить условие сужением, обновить результат; не разделять лишние сценарии.
- #128: считать длину только от начала последовательности, обходить уникальные ключи map.

Добавлять по мере решения.
