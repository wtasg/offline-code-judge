INSERT INTO problems (id, title, description, difficulty, constraints_json, limits_json) VALUES
(6, 'Climbing Stairs', 'You are climbing a staircase. It takes `n` steps to reach the top.

Each time you can either climb 1 or 2 steps. In how many distinct ways can you climb to the top?

**Input:** A single integer `n`.
**Output:** The number of distinct ways to climb to the top.

**Example:**
- Input: `3`
- Output: `3`
- Explanation: 1+1+1, 1+2, 2+1', 'easy', '{"n": {"min": 1, "max": 45}}', '{"time_ms": 2000, "memory_mb": 128}'),
(7, 'Roman to Integer', 'Given a roman numeral string `s`, convert it to an integer.

Roman numerals use the following symbols:
| Symbol | Value |
|--------|-------|
| I | 1 |
| V | 5 |
| X | 10 |
| L | 50 |
| C | 100 |
| D | 500 |
| M | 1000 |

Subtractive notation: IV=4, IX=9, XL=40, XC=90, CD=400, CM=900.

**Input:** A roman numeral string.
**Output:** The integer value.

**Example:**
- Input: `MCMXCIV`
- Output: `1994`', 'easy', '{"length": {"min": 1, "max": 15}}', '{"time_ms": 2000, "memory_mb": 128}'),
(8, 'Happy Number', 'A **happy number** is defined by the following process:

1. Start with any positive integer.
2. Replace it with the sum of the squares of its digits.
3. Repeat until the number equals 1 (happy), or cycles endlessly without reaching 1 (not happy).

**Input:** A single integer `n`.
**Output:** `true` if happy, `false` otherwise.

**Example:**
- Input: `19`
- Output: `true`
- Explanation: 1²+9²=82 → 8²+2²=68 → 6²+8²=100 → 1²=1', 'easy', '{"n": {"min": 1, "max": 2147483647}}', '{"time_ms": 2000, "memory_mb": 128}'),
(9, 'Add Digits', 'Given an integer `num`, repeatedly add all its digits until the result has only one digit. Return that result.

**Input:** A non-negative integer `num`.
**Output:** The single-digit result.

**Example:**
- Input: `38`
- Output: `2`
- Explanation: 3+8=11, 1+1=2', 'easy', '{"num": {"min": 0, "max": 2147483647}}', '{"time_ms": 2000, "memory_mb": 128}'),
(10, 'Length of Last Word', 'Given a string `s` consisting of words and spaces, return the length of the **last** word in the string.

A word is a maximal substring consisting of non-space characters.

**Input:** A string (may have leading/trailing spaces).
**Output:** An integer — the length of the last word.

**Example:**
- Input: `Hello World`
- Output: `5`', 'easy', '{"length": {"min": 1, "max": 10000}}', '{"time_ms": 2000, "memory_mb": 128}'),
(11, 'Reverse Integer', 'Given a signed 32-bit integer `x`, return `x` with its digits reversed.

If reversing causes the value to go outside the signed 32-bit integer range [-2³¹, 2³¹-1], return 0.

**Input:** A single integer.
**Output:** The reversed integer, or 0 if it overflows 32-bit signed range.

**Example:**
- Input: `123`
- Output: `321`

- Input: `120`
- Output: `21`', 'medium', '{"x": {"min": -2147483648, "max": 2147483647}}', '{"time_ms": 2000, "memory_mb": 128}'),
(12, 'Zigzag Conversion', 'The string `"PAYPALISHIRING"` is written in a zigzag pattern on a given number of rows like this:

```
P   A   H   N
A P L S I I G
Y   I   R
```

And then read line by line: `"PAHNAPLSIIGYIR"`

**Input:** Line 1: the string `s`. Line 2: the number of rows `numRows`.
**Output:** The string read line by line after zigzag arrangement.

**Example:**
- Input:
```
PAYPALISHIRING
3
```
- Output: `PAHNAPLSIIGYIR`', 'medium', '{"length": {"min": 1, "max": 1000}, "numRows": {"min": 1, "max": 1000}}', '{"time_ms": 2000, "memory_mb": 128}'),
(13, 'Single Number III', 'Given an integer array `nums`, in which exactly two elements appear only once and all the other elements appear exactly twice, find the two elements that appear only once.

**Input:** Space-separated integers.
**Output:** The two unique integers, separated by a space, in ascending order.

**Example:**
- Input: `1 2 1 3 2 5`
- Output: `3 5`', 'medium', '{"n": {"min": 2, "max": 30000}}', '{"time_ms": 2000, "memory_mb": 128}'),
(14, 'Longest Palindromic Substring', 'Given a string `s`, return the longest palindromic substring in `s`.

A palindrome reads the same forwards and backwards.

If there are multiple answers of the same maximum length, return the one that starts at the smallest index.

**Input:** A string.
**Output:** The longest palindromic substring.

**Example:**
- Input: `racecar`
- Output: `racecar`

- Input: `cbbd`
- Output: `bb`', 'medium', '{"length": {"min": 1, "max": 1000}}', '{"time_ms": 2000, "memory_mb": 128}'),
(15, 'First Missing Positive', 'Given an unsorted integer array `nums`, return the smallest missing positive integer.

You must implement an algorithm that runs in O(n) time and uses O(1) auxiliary space.

**Input:** Space-separated integers.
**Output:** The smallest missing positive integer.

**Example:**
- Input: `3 4 -1 1`
- Output: `2`

- Input: `7 8 9 11 12`
- Output: `1`', 'hard', '{"n": {"min": 1, "max": 100000}}', '{"time_ms": 2000, "memory_mb": 128}'),
(16, 'Median of Two Sorted Arrays', 'Given two sorted arrays `nums1` and `nums2`, return the median of the two sorted arrays combined.

The overall run time complexity should be O(log(m+n)).

**Input:** Line 1: space-separated integers for `nums1` (empty line if empty). Line 2: space-separated integers for `nums2` (empty line if empty).
**Output:** The median value. Print with one decimal place (e.g. `2.0` or `2.5`).

**Example:**
- Input:
```
1 3
2
```
- Output: `2.0`', 'hard', '{"m": {"min": 0, "max": 1000}, "n": {"min": 0, "max": 1000}}', '{"time_ms": 2000, "memory_mb": 128}'),
(17, 'Trapping Rain Water', 'Given `n` non-negative integers representing an elevation map where the width of each bar is 1, compute how much water it can trap after raining.

**Input:** Space-separated non-negative integers representing the height map.
**Output:** The total water trapped.

**Example:**
- Input: `0 1 0 2 1 0 1 3 2 1 2 1`
- Output: `6`', 'hard', '{"n": {"min": 1, "max": 100000}}', '{"time_ms": 2000, "memory_mb": 128}');

-- Test cases for Climbing Stairs
INSERT INTO test_cases (problem_id, input, output, is_hidden) VALUES
(6, '1', '1', FALSE),
(6, '2', '2', FALSE),
(6, '3', '3', FALSE),
(6, '5', '8', FALSE),
(6, '10', '89', TRUE),
(6, '45', '1836311903', TRUE);

-- Test cases for Roman to Integer
INSERT INTO test_cases (problem_id, input, output, is_hidden) VALUES
(7, 'III', '3', FALSE),
(7, 'IV', '4', FALSE),
(7, 'LVIII', '58', FALSE),
(7, 'MCMXCIV', '1994', FALSE),
(7, 'IX', '9', TRUE),
(7, 'XL', '40', TRUE),
(7, 'MMMDCCXLIX', '3749', TRUE);

-- Test cases for Happy Number
INSERT INTO test_cases (problem_id, input, output, is_hidden) VALUES
(8, '1', 'true', FALSE),
(8, '7', 'true', FALSE),
(8, '19', 'true', FALSE),
(8, '2', 'false', FALSE),
(8, '4', 'false', TRUE),
(8, '100', 'true', TRUE);

-- Test cases for Add Digits
INSERT INTO test_cases (problem_id, input, output, is_hidden) VALUES
(9, '0', '0', FALSE),
(9, '9', '9', FALSE),
(9, '10', '1', FALSE),
(9, '38', '2', FALSE),
(9, '100', '1', TRUE),
(9, '999', '9', TRUE);

-- Test cases for Length of Last Word
INSERT INTO test_cases (problem_id, input, output, is_hidden) VALUES
(10, 'Hello World', '5', FALSE),
(10, '   fly me   to   the moon  ', '4', FALSE),
(10, 'luffy is still joyboy', '6', FALSE),
(10, 'a', '1', FALSE),
(10, 'a ', '1', TRUE);

-- Test cases for Reverse Integer
INSERT INTO test_cases (problem_id, input, output, is_hidden) VALUES
(11, '123', '321', FALSE),
(11, '-123', '-321', FALSE),
(11, '120', '21', FALSE),
(11, '0', '0', FALSE),
(11, '1534236469', '0', TRUE);

-- Test cases for Zigzag Conversion
INSERT INTO test_cases (problem_id, input, output, is_hidden) VALUES
(12, 'PAYPALISHIRING
3', 'PAHNAPLSIIGYIR', FALSE),
(12, 'PAYPALISHIRING
4', 'PINALSIGYAHRPI', FALSE),
(12, 'A
1', 'A', FALSE),
(12, 'AB
1', 'AB', TRUE),
(12, 'ABCDE
2', 'ACEBD', TRUE);

-- Test cases for Single Number III
INSERT INTO test_cases (problem_id, input, output, is_hidden) VALUES
(13, '1 2 1 3 2 5', '3 5', FALSE),
(13, '4 3 4 6', '3 6', FALSE),
(13, '-1 0', '-1 0', FALSE),
(13, '0 1', '0 1', FALSE),
(13, '2 3 1 2 5 3', '1 5', TRUE);

-- Test cases for Longest Palindromic Substring
INSERT INTO test_cases (problem_id, input, output, is_hidden) VALUES
(14, 'racecar', 'racecar', FALSE),
(14, 'cbbd', 'bb', FALSE),
(14, 'abba', 'abba', FALSE),
(14, 'a', 'a', FALSE),
(14, 'abcba', 'abcba', TRUE),
(14, 'aaaa', 'aaaa', TRUE);

-- Test cases for First Missing Positive
INSERT INTO test_cases (problem_id, input, output, is_hidden) VALUES
(15, '1 2 0', '3', FALSE),
(15, '3 4 -1 1', '2', FALSE),
(15, '7 8 9 11 12', '1', FALSE),
(15, '1', '2', FALSE),
(15, '2 1', '3', TRUE),
(15, '1 2 3', '4', TRUE);

-- Test cases for Median of Two Sorted Arrays
INSERT INTO test_cases (problem_id, input, output, is_hidden) VALUES
(16, '1 3
2', '2.0', FALSE),
(16, '1 2
3 4', '2.5', FALSE),
(16, '0 0
0 0', '0.0', FALSE),
(16, '
1', '1.0', FALSE),
(16, '2
', '2.0', TRUE),
(16, '1 3
2 4', '2.5', TRUE);

-- Test cases for Trapping Rain Water
INSERT INTO test_cases (problem_id, input, output, is_hidden) VALUES
(17, '0 1 0 2 1 0 1 3 2 1 2 1', '6', FALSE),
(17, '4 2 0 3 2 5', '9', FALSE),
(17, '4 2 3', '1', FALSE),
(17, '1 0 1', '1', TRUE),
(17, '3 0 2 0 4', '7', TRUE);

INSERT INTO paths (id, name, description) VALUES
(2, 'LeetCode Classics', 'A curated set of classic LeetCode problems spanning easy to hard.');

INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES
(2, 6, 1),
(2, 7, 2),
(2, 8, 3),
(2, 9, 4),
(2, 10, 5),
(2, 11, 6),
(2, 12, 7),
(2, 13, 8),
(2, 14, 9),
(2, 15, 10),
(2, 16, 11),
(2, 17, 12);



-- Batch 2: Problems 18-45
INSERT INTO problems (id, title, description, difficulty, constraints_json, limits_json) VALUES
(18, 'Candy', 'There are `n` children standing in a line. Each child is assigned a rating value given in the array `ratings`.

Distribute candies with these rules:
- Every child must have at least one candy.
- Children with a higher rating than their adjacent neighbor must get more candies.

Return the **minimum** total number of candies.

**Input:** Space-separated integers (the ratings array).
**Output:** An integer — the minimum total candies.

**Example:**
- Input: `1 0 2`
- Output: `5`
- Explanation: Candies: [2,1,2], total = 5', 'hard', '{"n": {"min": 1, "max": 20000}}', '{"time_ms": 3000, "memory_mb": 128}'),
(19, 'Maximal Square', 'Given an `m x n` binary matrix filled with `''0''`s and `''1''`s, find the largest square containing only `''1''`s and return its area.

**Input:** First line contains two integers `R C` (rows and columns). Then `R` lines follow, each containing `C` space-separated `0` or `1` values.
**Output:** An integer — the area of the largest all-1s square.

**Example:**
- Input:
  ```
  4 5
  1 0 1 0 0
  1 0 1 1 1
  1 1 1 1 1
  1 0 0 1 0
  ```
- Output: `4`', 'medium', '{"m": {"min": 1, "max": 300}, "n": {"min": 1, "max": 300}}', '{"time_ms": 3000, "memory_mb": 128}'),
(20, 'Longest Common Prefix', 'Write a function to find the longest common prefix string amongst an array of strings.

If there is no common prefix, return an empty string `""`.

**Input:** First line is `N` (number of strings). Then `N` lines follow, each with one string.
**Output:** The longest common prefix string (or a blank line if none).

**Example:**
- Input:
  ```
  3
  flower
  flow
  flight
  ```
- Output: `fl`', 'easy', '{"n": {"min": 1, "max": 200}, "len": {"min": 0, "max": 200}}', '{"time_ms": 2000, "memory_mb": 128}'),
(21, 'Is Subsequence', 'Given two strings `s` and `t`, return `true` if `s` is a subsequence of `t`, or `false` otherwise.

A subsequence of a string is a new string formed by deleting some characters (possibly none) without disturbing the relative order of the remaining characters.

**Input:** Two lines — `s` on the first line, `t` on the second line.
**Output:** `true` or `false`.

**Example:**
- Input:
  ```
  abc
  ahbgdc
  ```
- Output: `true`', 'easy', '{"s_len": {"min": 0, "max": 100}, "t_len": {"min": 0, "max": 10000}}', '{"time_ms": 2000, "memory_mb": 128}'),
(22, 'Repeated Substring Pattern', 'Given a string `s`, check if it can be constructed by taking a substring of it and appending multiple copies of the substring together.

**Input:** A string.
**Output:** `true` or `false`.

**Example:**
- Input: `abab`
- Output: `true`
- Explanation: Substring `ab` repeated twice.', 'easy', '{"len": {"min": 1, "max": 10000}}', '{"time_ms": 2000, "memory_mb": 128}'),
(23, 'Find Complement', 'The **complement** of an integer is the integer you get when you flip all the `0`s to `1`s and all the `1`s to `0`s in its binary representation.

For example, the integer `5` is `101` in binary and its complement is `010` which is `2`.

**Input:** A positive integer.
**Output:** Its complement integer.

**Example:**
- Input: `5`
- Output: `2`', 'easy', '{"n": {"min": 1, "max": 2147483647}}', '{"time_ms": 2000, "memory_mb": 128}'),
(24, 'Majority Element', 'Given an array `nums` of size `n`, return the majority element.

The majority element is the element that appears more than `⌊n/2⌋` times. You may assume it always exists.

**Input:** Space-separated integers.
**Output:** The majority element.

**Example:**
- Input: `3 2 3`
- Output: `3`', 'easy', '{"n": {"min": 1, "max": 50000}}', '{"time_ms": 2000, "memory_mb": 128}'),
(25, 'Reverse Vowels of a String', 'Given a string `s`, reverse only all the vowels in the string and return it.

The vowels are `a`, `e`, `i`, `o`, `u`, and can appear in both lower and upper cases.

**Input:** A string.
**Output:** The string with vowels reversed.

**Example:**
- Input: `hello`
- Output: `holle`', 'easy', '{"len": {"min": 1, "max": 300000}}', '{"time_ms": 2000, "memory_mb": 128}'),
(26, 'Longest Substring Without Repeating Characters', 'Given a string `s`, find the length of the **longest substring** without repeating characters.

**Input:** A string (may be empty).
**Output:** An integer — the length of the longest such substring.

**Example:**
- Input: `abcabcbb`
- Output: `3`
- Explanation: `abc` has length 3.', 'medium', '{"len": {"min": 0, "max": 50000}}', '{"time_ms": 2000, "memory_mb": 128}'),
(27, 'Best Time to Buy and Sell Stock', 'You are given an array `prices` where `prices[i]` is the price of a given stock on the `i`th day.

You want to maximize profit by choosing a **single day to buy** and a **different day in the future to sell**.

Return the maximum profit you can achieve. If no profit, return `0`.

**Input:** Space-separated integers (prices).
**Output:** An integer — maximum profit.

**Example:**
- Input: `7 1 5 3 6 4`
- Output: `5`', 'easy', '{"n": {"min": 1, "max": 100000}}', '{"time_ms": 2000, "memory_mb": 128}'),
(28, 'Single Number', 'Given a non-empty array of integers `nums`, every element appears **twice** except for one. Find that single one.

You must implement a solution with linear runtime complexity and use only constant extra space.

**Input:** Space-separated integers.
**Output:** The single integer.

**Example:**
- Input: `2 2 1`
- Output: `1`', 'easy', '{"n": {"min": 1, "max": 30000}}', '{"time_ms": 2000, "memory_mb": 128}'),
(29, 'Number of 1 Bits', 'Write a function that takes the binary representation of a positive integer and returns the number of set bits it has (also known as the Hamming weight).

**Input:** A non-negative integer.
**Output:** The number of `1` bits.

**Example:**
- Input: `11`
- Output: `3`
- Explanation: `11` = `1011` in binary has three 1s.', 'easy', '{"n": {"min": 0, "max": 4294967295}}', '{"time_ms": 2000, "memory_mb": 128}'),
(30, 'Contains Duplicate', 'Given an integer array `nums`, return `true` if any value appears at least twice in the array, and `false` if every element is distinct.

**Input:** Space-separated integers.
**Output:** `true` or `false`.

**Example:**
- Input: `1 2 3 1`
- Output: `true`', 'easy', '{"n": {"min": 1, "max": 100000}}', '{"time_ms": 2000, "memory_mb": 128}'),
(31, 'Power of Two', 'Given an integer `n`, return `true` if it is a power of two. Otherwise, return `false`.

**Input:** An integer.
**Output:** `true` or `false`.

**Example:**
- Input: `16`
- Output: `true`', 'easy', '{"n": {"min": -2147483648, "max": 2147483647}}', '{"time_ms": 2000, "memory_mb": 128}'),
(32, 'Running Sum of 1d Array', 'Given an array `nums`, return the running sum where `runningSum[i] = sum(nums[0] + ... + nums[i])`.

**Input:** Space-separated integers.
**Output:** Space-separated running sums.

**Example:**
- Input: `1 2 3 4`
- Output: `1 3 6 10`', 'easy', '{"n": {"min": 1, "max": 1000}}', '{"time_ms": 2000, "memory_mb": 128}'),
(33, 'Best Time to Buy and Sell Stock II', 'You are given an integer array `prices`. On each day you may buy and/or sell the stock (at most one share at a time, but you can buy then immediately sell same day).

Find and return the **maximum profit**.

**Input:** Space-separated prices.
**Output:** Maximum profit.

**Example:**
- Input: `7 1 5 3 6 4`
- Output: `7`
- Explanation: Buy@1 sell@5 (profit 4) + buy@3 sell@6 (profit 3) = 7.', 'medium', '{"n": {"min": 1, "max": 30000}}', '{"time_ms": 2000, "memory_mb": 128}'),
(34, 'Single Number II', 'Given an integer array `nums` where every element appears **three times** except for one, which appears exactly once. Find the single element and return it.

You must implement a solution with linear time complexity and constant space.

**Input:** Space-separated integers.
**Output:** The unique integer.

**Example:**
- Input: `2 2 3 2`
- Output: `3`', 'medium', '{"n": {"min": 1, "max": 30000}}', '{"time_ms": 2000, "memory_mb": 128}'),
(35, 'Next Greater Element I', 'The **next greater element** of element `x` in array `nums1` is the first greater element to the right of `x` in `nums2` (which is a superset of `nums1`). Return `-1` if it does not exist.

**Input:** Two lines — `nums1` (space-separated) on the first line, `nums2` (space-separated) on the second line.
**Output:** Space-separated results for each element of `nums1`.

**Example:**
- Input:
  ```
  4 1 2
  1 3 4 2
  ```
- Output: `-1 3 -1`', 'easy', '{"nums1_len": {"min": 1, "max": 1000}, "nums2_len": {"min": 1, "max": 1000}}', '{"time_ms": 2000, "memory_mb": 128}'),
(36, 'Valid Parenthesis String', 'Given a string `s` containing only `(`, `)` and `*`, return `true` if `s` is valid.

Rules:
- Every left parenthesis must have a corresponding right parenthesis.
- Every right parenthesis must have a corresponding left parenthesis.
- `*` can be treated as a single right parenthesis `)`, or a single left parenthesis `(`, or an empty string `""`.

**Input:** A string.
**Output:** `true` or `false`.

**Example:**
- Input: `(*)`
- Output: `true`', 'medium', '{"len": {"min": 1, "max": 100}}', '{"time_ms": 2000, "memory_mb": 128}'),
(37, 'Count Binary Substrings', 'Give a binary string `s`, return the number of non-empty substrings that have the same number of `0`s and `1`s, and all the `0`s and all the `1`s in these substrings are grouped consecutively.

**Input:** A binary string.
**Output:** An integer count.

**Example:**
- Input: `00110011`
- Output: `6`', 'easy', '{"len": {"min": 1, "max": 50000}}', '{"time_ms": 2000, "memory_mb": 128}'),
(38, 'Binary Gap', 'Given a positive integer `n`, find and return the **longest distance** between any two adjacent `1`s in the binary representation of `n`. If there are no two adjacent `1`s, return `0`.

**Input:** A positive integer.
**Output:** The longest distance.

**Example:**
- Input: `22`
- Output: `2`
- Explanation: `22 = 10110`, 1s at positions 1,2,4 (0-indexed from right); max gap = 4-2 = 2.', 'easy', '{"n": {"min": 1, "max": 2147483647}}', '{"time_ms": 2000, "memory_mb": 128}'),
(39, 'Jewels and Stones', 'You''re given strings `jewels` representing the types of stones that are jewels, and `stones` representing the stones you have. Each character in `stones` is a type of stone you have. You want to know how many of the stones you have are also jewels.

Letters are case sensitive.

**Input:** Two lines — `jewels` on the first line, `stones` on the second line.
**Output:** The count of stones that are jewels.

**Example:**
- Input:
  ```
  aA
  aAAbbbb
  ```
- Output: `3`', 'easy', '{"len": {"min": 1, "max": 50}}', '{"time_ms": 2000, "memory_mb": 128}'),
(40, 'Ransom Note', 'Given two strings `ransomNote` and `magazine`, return `true` if `ransomNote` can be constructed by using the letters from `magazine` and `false` otherwise.

Each letter in `magazine` can only be used once.

**Input:** Two lines — `ransomNote` on the first line, `magazine` on the second line.
**Output:** `true` or `false`.

**Example:**
- Input:
  ```
  aa
  aab
  ```
- Output: `true`', 'medium', '{"len": {"min": 1, "max": 100000}}', '{"time_ms": 2000, "memory_mb": 128}'),
(41, 'Counting Bits', 'Given an integer `n`, return an array `ans` of length `n + 1` such that for each `i` (0 <= i <= n), `ans[i]` is the number of `1`s in the binary representation of `i`.

**Input:** A non-negative integer `n`.
**Output:** Space-separated integers from index `0` to `n`.

**Example:**
- Input: `5`
- Output: `0 1 1 2 1 2`', 'easy', '{"n": {"min": 0, "max": 100000}}', '{"time_ms": 2000, "memory_mb": 128}'),
(42, 'Pascal''s Triangle Row', 'Given an integer `rowIndex`, return the `rowIndex`th (0-indexed) row of Pascal''s triangle.

In Pascal''s triangle, each number is the sum of the two numbers directly above it.

**Input:** A non-negative integer `rowIndex`.
**Output:** Space-separated integers of that row.

**Example:**
- Input: `3`
- Output: `1 3 3 1`', 'easy', '{"rowIndex": {"min": 0, "max": 33}}', '{"time_ms": 2000, "memory_mb": 128}'),
(43, 'Goal Parser Interpretation', 'You own a **Goal Parser** that can interpret a string `command`. The `command` consists of `"G"`, `"()"`, and/or `"(al)"`.

- `"G"` → `"G"`
- `"()"` → `"o"`
- `"(al)"` → `"al"`

Return the **Goal Parser** interpretation of `command`.

**Input:** A command string.
**Output:** The interpreted string.

**Example:**
- Input: `G()(al)`
- Output: `Goal`', 'easy', '{"len": {"min": 1, "max": 100}}', '{"time_ms": 2000, "memory_mb": 128}'),
(44, 'Letter Combinations of a Phone Number', 'Given a string containing digits from `2-9`, return all possible letter combinations that the number could represent. Return sorted in lexicographic order.

Phone digit map: 2→abc, 3→def, 4→ghi, 5→jkl, 6→mno, 7→pqrs, 8→tuv, 9→wxyz.

**Input:** A digit string (non-empty).
**Output:** Space-separated combinations in lexicographic order.

**Example:**
- Input: `23`
- Output: `ad ae af bd be bf cd ce cf`', 'medium', '{"len": {"min": 1, "max": 4}}', '{"time_ms": 2000, "memory_mb": 128}'),
(45, 'Top K Frequent Elements', 'Given an integer array `nums` and an integer `k`, return the `k` most frequent elements sorted in ascending order.

**Input:** Two lines — space-separated integers on the first line, `k` on the second line.
**Output:** Space-separated integers sorted ascending.

**Example:**
- Input:
  ```
  1 1 1 2 2 3
  2
  ```
- Output: `1 2`', 'medium', '{"n": {"min": 1, "max": 100000}, "k": {"min": 1, "max": 100000}}', '{"time_ms": 2000, "memory_mb": 128}'),
(46, 'Find All Anagrams in a String', 'Given two strings `s` and `p`, return an array of all the start indices of `p`''s anagrams in `s`.

You may return the answer in **any order**.

An **anagram** is a string formed by rearranging the characters of another string.

**Implement:** `solve(s, p)` — return a list/array of starting 0-based indices.

**Example:**
- `solve("cbaebabacd", "abc")` → `[0, 6]`
- `solve("abab", "ab")` → `[0, 1, 2]`', 'medium', '{"s_length": {"min": 1, "max": 30000}, "p_length": {"min": 1, "max": 30000}}', '{"time_ms": 2000, "memory_mb": 128}')
ON CONFLICT (id) DO NOTHING;

INSERT INTO test_cases (problem_id, input, output) VALUES
(18, '1 0 2', '5'),
(18, '1 2 2', '4'),
(18, '3 0 6 1 5', '8'),
(18, '1 3 4 5 2', '11'),
(18, '5', '1'),
(18, '3 2 1', '6'),
(19, '4 5
1 0 1 0 0
1 0 1 1 1
1 1 1 1 1
1 0 0 1 0', '4'),
(19, '2 2
0 1
1 0', '1'),
(19, '1 1
0', '0'),
(19, '3 4
1 1 1 1
1 1 1 1
1 1 1 1', '9'),
(19, '1 3
1 1 1', '1'),
(20, '3
flower
flow
flight', 'fl'),
(20, '3
dog
racecar
car', ''),
(20, '1
hello', 'hello'),
(20, '2
interstate
interchange', 'inter'),
(20, '4
a
ab
abc
abcd', 'a'),
(21, 'abc
ahbgdc', 'true'),
(21, 'axc
ahbgdc', 'false'),
(21, 'ace
abcde', 'true'),
(21, 'aec
abcde', 'false'),
(21, 'b
abc', 'true'),
(22, 'abab', 'true'),
(22, 'aba', 'false'),
(22, 'abcabcabcabc', 'true'),
(22, 'a', 'false'),
(22, 'aabaabaab', 'true'),
(23, '5', '2'),
(23, '1', '0'),
(23, '7', '0'),
(23, '10', '5'),
(23, '12', '3'),
(24, '3 2 3', '3'),
(24, '2 2 1 1 1 2 2', '2'),
(24, '1', '1'),
(24, '6 5 5', '5'),
(24, '1 1 1 2 2', '1'),
(25, 'hello', 'holle'),
(25, 'leetcode', 'leotcede'),
(25, 'aeiou', 'uoiea'),
(25, 'AaBbCcDd', 'aAbBCcDd'),
(25, 'bcdfg', 'bcdfg'),
(26, 'abcabcbb', '3'),
(26, 'bbbbb', '1'),
(26, 'pwwkew', '3'),
(26, 'dvdf', '3'),
(26, 'au', '2'),
(27, '7 1 5 3 6 4', '5'),
(27, '7 6 4 3 1', '0'),
(27, '1 2', '1'),
(27, '2 4 1', '2'),
(27, '3 3 5 0 0 3 1 4', '4'),
(28, '2 2 1', '1'),
(28, '4 1 2 1 2', '4'),
(28, '1', '1'),
(28, '5 3 5 7 3', '7'),
(28, '-1 1 -1', '1'),
(29, '11', '3'),
(29, '128', '1'),
(29, '255', '8'),
(29, '1', '1'),
(29, '4294967293', '31'),
(30, '1 2 3 1', 'true'),
(30, '1 2 3 4', 'false'),
(30, '1 1 1 3 3 4 3 2 4 2', 'true'),
(30, '5', 'false'),
(30, '0 0', 'true'),
(31, '1', 'true'),
(31, '16', 'true'),
(31, '3', 'false'),
(31, '-16', 'false'),
(31, '64', 'true'),
(32, '1 2 3 4', '1 3 6 10'),
(32, '1 1 1 1 1', '1 2 3 4 5'),
(32, '3 1 2 10 1', '3 4 6 16 17'),
(32, '5', '5'),
(32, '0 0 0 0', '0 0 0 0'),
(33, '7 1 5 3 6 4', '7'),
(33, '1 2 3 4 5', '4'),
(33, '7 6 4 3 1', '0'),
(33, '1 2', '1'),
(33, '3 3 5 0 0 3 1 4', '8'),
(34, '2 2 3 2', '3'),
(34, '0 1 0 1 0 1 99', '99'),
(34, '1 1 1 2 2 2 3', '3'),
(34, '5 5 5 7', '7'),
(34, '-1 -1 -1 2', '2'),
(35, '4 1 2
1 3 4 2', '-1 3 -1'),
(35, '2 4
1 2 3 4', '3 -1'),
(35, '1
1 2 3', '2'),
(35, '3
3 2 1', '-1'),
(35, '1 3 5 2 4
6 5 4 3 2 1 7', '7 7 7 7 7'),
(36, '()', 'true'),
(36, '(*)', 'true'),
(36, '(*))', 'true'),
(36, '*(', 'false'),
(36, '(((*)))', 'true'),
(37, '00110011', '6'),
(37, '10101', '4'),
(37, '0011', '2'),
(37, '1', '0'),
(37, '00001111', '4'),
(38, '22', '2'),
(38, '5', '2'),
(38, '6', '1'),
(38, '8', '0'),
(38, '1', '0'),
(39, 'aA
aAAbbbb', '3'),
(39, 'z
ZZ', '0'),
(39, 'aAbBcC
abc', '3'),
(39, 'abc
zyx', '0'),
(39, 'z
ZzZz', '2'),
(40, 'a
b', 'false'),
(40, 'aa
ab', 'false'),
(40, 'aa
aab', 'true'),
(40, 'abc
aabbcc', 'true'),
(40, 'hello
world', 'false'),
(41, '2', '0 1 1'),
(41, '5', '0 1 1 2 1 2'),
(41, '0', '0'),
(41, '1', '0 1'),
(41, '7', '0 1 1 2 1 2 2 3'),
(42, '3', '1 3 3 1'),
(42, '0', '1'),
(42, '1', '1 1'),
(42, '4', '1 4 6 4 1'),
(42, '5', '1 5 10 10 5 1'),
(43, 'G()(al)', 'Goal'),
(43, 'G()()()()(al)', 'Gooooal'),
(43, '(al)G(al)()()G', 'alGalooG'),
(43, '()', 'o'),
(43, '(al)', 'al'),
(44, '23', 'ad ae af bd be bf cd ce cf'),
(44, '2', 'a b c'),
(44, '9', 'w x y z'),
(44, '79', 'pw px py pz qw qx qy qz rw rx ry rz sw sx sy sz'),
(44, '234', 'adg adh adi aeg aeh aei afg afh afi bdg bdh bdi beg beh bei bfg bfh bfi cdg cdh cdi ceg ceh cei cfg cfh cfi'),
(45, '1 1 1 2 2 3
2', '1 2'),
(45, '1
1', '1'),
(45, '1 1 2 2 3
2', '1 2'),
(45, '4 4 4 4 3 3 3 2 2 1
2', '3 4'),
(45, '5 3 1 1 1 3 5 5 5
2', '1 5')
ON CONFLICT DO NOTHING;

DO $$
BEGIN
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 18, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 19, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 20, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 21, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 22, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 23, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 24, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 25, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 26, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 27, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 28, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 29, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 30, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 31, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 32, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 33, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 34, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 35, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 36, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 37, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 38, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 39, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 40, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 41, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 42, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 43, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 44, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 45, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
    INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES (2, 46, (SELECT COALESCE(MAX(order_index), 0) + 1 FROM path_nodes WHERE path_id = 2)) ON CONFLICT DO NOTHING;
END $$;

-- Test cases for Problem 46 (Find All Anagrams in a String)
INSERT INTO test_cases (problem_id, input, output, is_hidden) VALUES
(46, 'cbaebabacd
abc', '0 6', FALSE),
(46, 'abab
ab', '0 1 2', FALSE),
(46, 'abcdef
xyz', '', FALSE),
(46, 'a
a', '0', FALSE),
(46, 'aaaaa
aa', '0 1 2 3', TRUE),
(46, 'ab
abc', '', TRUE);