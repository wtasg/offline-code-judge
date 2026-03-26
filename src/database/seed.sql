-- Seed: Sample Problems

INSERT INTO problems (id, title, description, difficulty, constraints_json, limits_json) VALUES
(1, 'Two Sum',
'Given an array of integers `nums` and an integer `target`, return the indices of the two numbers that add up to `target`.

You may assume that each input has exactly one solution, and you may not use the same element twice.

Return the answer as two space-separated indices (0-based).

**Example:**
- Input: `nums = [2, 7, 11, 15]`, `target = 9`
- Output: `0 1`',
'easy',
'{"n": {"min": 2, "max": 10000}}',
'{"time_ms": 1000, "memory_mb": 128}'),

(2, 'FizzBuzz',
'Given an integer `n`, print numbers from 1 to `n`, but:
- For multiples of 3, print `Fizz`
- For multiples of 5, print `Buzz`
- For multiples of both 3 and 5, print `FizzBuzz`
- Otherwise, print the number

Print each value on a new line.

**Example:**
- Input: `5`
- Output:
```
1
2
Fizz
4
Buzz
```',
'easy',
'{"n": {"min": 1, "max": 100}}',
'{"time_ms": 1000, "memory_mb": 128}'),

(3, 'Reverse String',
'Given a string `s`, return the string reversed.

**Example:**
- Input: `hello`
- Output: `olleh`',
'easy',
'{"length": {"min": 1, "max": 100000}}',
'{"time_ms": 1000, "memory_mb": 128}'),

(4, 'Valid Parentheses',
'Given a string `s` containing just the characters `(`, `)`, `{`, `}`, `[` and `]`, determine if the input string is valid.

An input string is valid if:
1. Open brackets are closed by the same type of brackets.
2. Open brackets are closed in the correct order.
3. Every close bracket has a corresponding open bracket.

Print `true` if valid, `false` otherwise.

**Example:**
- Input: `()[]{}`
- Output: `true`',
'medium',
'{"length": {"min": 1, "max": 10000}}',
'{"time_ms": 1000, "memory_mb": 128}'),

(5, 'Maximum Subarray',
'Given an integer array `nums` (space-separated on one line), find the subarray with the largest sum and return its sum.

**Example:**
- Input: `-2 1 -3 4 -1 2 1 -5 4`
- Output: `6`
- Explanation: The subarray `[4, -1, 2, 1]` has the largest sum `6`.',
'medium',
'{"n": {"min": 1, "max": 100000}}',
'{"time_ms": 1000, "memory_mb": 128}');

-- Test cases for Two Sum
INSERT INTO test_cases (problem_id, input, output, is_hidden) VALUES
(1, '4
2 7 11 15
9', '0 1', FALSE),
(1, '3
3 2 4
6', '1 2', FALSE),
(1, '2
3 3
6', '0 1', TRUE);

-- Test cases for FizzBuzz
INSERT INTO test_cases (problem_id, input, output, is_hidden) VALUES
(2, '5', '1
2
Fizz
4
Buzz', FALSE),
(2, '15', '1
2
Fizz
4
Buzz
Fizz
7
8
Fizz
Buzz
11
Fizz
13
14
FizzBuzz', FALSE),
(2, '3', '1
2
Fizz', TRUE);

-- Test cases for Reverse String
INSERT INTO test_cases (problem_id, input, output, is_hidden) VALUES
(3, 'hello', 'olleh', FALSE),
(3, 'world', 'dlrow', FALSE),
(3, 'abcdef', 'fedcba', TRUE);

-- Test cases for Valid Parentheses
INSERT INTO test_cases (problem_id, input, output, is_hidden) VALUES
(4, '()[]{}', 'true', FALSE),
(4, '(]', 'false', FALSE),
(4, '([)]', 'false', TRUE),
(4, '{[]}', 'true', TRUE);

-- Test cases for Maximum Subarray
INSERT INTO test_cases (problem_id, input, output, is_hidden) VALUES
(5, '-2 1 -3 4 -1 2 1 -5 4', '6', FALSE),
(5, '1', '1', FALSE),
(5, '5 4 -1 7 8', '23', TRUE);

-- Seed: Sample Path
INSERT INTO paths (id, name, description) VALUES
(1, 'Beginner Basics', 'Start here to learn fundamental programming concepts through practice.');

INSERT INTO path_nodes (path_id, problem_id, order_index) VALUES
(1, 2, 1),
(1, 3, 2),
(1, 1, 3),
(1, 4, 4),
(1, 5, 5);
