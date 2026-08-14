-- Seed: problem templates and platform-wrapper interface specs for problems 1-5
-- This file runs after seed.sql (04-templates.sql in docker-entrypoint-initdb.d)

-- ── Schema ──────────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS problem_templates (
    id SERIAL PRIMARY KEY,
    problem_id INTEGER NOT NULL REFERENCES problems(id) ON DELETE CASCADE,
    language VARCHAR(30) NOT NULL,
    template_code TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_problem_templates UNIQUE (problem_id, language)
);

CREATE INDEX IF NOT EXISTS idx_problem_templates_problem_id ON problem_templates(problem_id);

-- ── Update interface_json for problems 1-5 (platform_wrapper mode) ──────────

UPDATE problems SET
    description = 'Given an array of integers `nums` and an integer `target`, return the indices of the two numbers that add up to `target`.

You may assume each input has exactly one solution and you may not use the same element twice.

**Implement:** `solve(nums, target)` — return a list/array of two 0-based indices.

**Example:**
- `solve([2, 7, 11, 15], 9)` → `[0, 1]`
- `solve([3, 2, 4], 6)` → `[1, 2]`',
    interface_json = $JSON${"function_name":"solve","input_mode":"platform_wrapper","parser_version":1,"arguments":[{"name":"_n","type":"int","line":0},{"name":"nums","type":"int[]","line":1,"format":"space-separated"},{"name":"target","type":"int","line":2}],"return":{"type":"int[]","format":"space-separated"}}$JSON$::jsonb
WHERE id = 1;

UPDATE problems SET
    description = 'Given an integer `n`, return a string with FizzBuzz output for numbers 1 to `n`, with each value separated by a newline.

- Multiples of 3 → `Fizz`
- Multiples of 5 → `Buzz`
- Multiples of both → `FizzBuzz`
- Otherwise → the number itself

**Implement:** `solve(n)` — return the full output as a newline-joined string.

**Example:**
- `solve(5)` → `"1\n2\nFizz\n4\nBuzz"`',
    interface_json = $JSON${"function_name":"solve","input_mode":"platform_wrapper","parser_version":1,"arguments":[{"name":"n","type":"int","line":0}],"return":{"type":"string"}}$JSON$::jsonb
WHERE id = 2;

UPDATE problems SET
    description = 'Given a string `s`, return the string reversed.

**Implement:** `solve(s)` — return the reversed string.

**Example:**
- `solve("hello")` → `"olleh"`
- `solve("world")` → `"dlrow"`',
    interface_json = $JSON${"function_name":"solve","input_mode":"platform_wrapper","parser_version":1,"arguments":[{"name":"s","type":"string","line":0}],"return":{"type":"string"}}$JSON$::jsonb
WHERE id = 3;

UPDATE problems SET
    description = 'Given a string `s` containing only `(`, `)`, `{`, `}`, `[` and `]`, determine if the input string is valid.

An input string is valid if:
1. Open brackets are closed by the same type of brackets.
2. Open brackets are closed in the correct order.
3. Every close bracket has a corresponding open bracket.

**Implement:** `solve(s)` — return `true` if valid, `false` otherwise.

**Example:**
- `solve("()[]{}")` → `true`
- `solve("(]")` → `false`
- `solve("{[]}")` → `true`',
    interface_json = $JSON${"function_name":"solve","input_mode":"platform_wrapper","parser_version":1,"arguments":[{"name":"s","type":"string","line":0}],"return":{"type":"bool"}}$JSON$::jsonb
WHERE id = 4;

UPDATE problems SET
    description = 'Given an integer array `nums`, find the contiguous subarray with the largest sum and return its sum.

**Implement:** `solve(nums)` — return the maximum subarray sum.

**Example:**
- `solve([-2, 1, -3, 4, -1, 2, 1, -5, 4])` → `6`
  (subarray `[4, -1, 2, 1]` has the largest sum 6)',
    interface_json = $JSON${"function_name":"solve","input_mode":"platform_wrapper","parser_version":1,"arguments":[{"name":"nums","type":"int[]","line":0,"format":"space-separated"}],"return":{"type":"int"}}$JSON$::jsonb
WHERE id = 5;

-- ── Templates: Problem 1 — Two Sum ─────────────────────────────────────────

INSERT INTO problem_templates (problem_id, language, template_code) VALUES
(1, 'python', $T$def solve(nums: list[int], target: int) -> list[int]:
    # Return the 0-based indices of the two numbers that add up to target
    pass$T$),
(1, 'javascript', $T$function solve(nums, target) {
    // Return an array of two 0-based indices that add up to target
}$T$),
(1, 'typescript_v6', $T$function solve(nums: number[], target: number): number[] {
    // Return the 0-based indices of the two numbers that add up to target
    return [];
}$T$),
(1, 'go', $T$func solve(nums []int, target int) []int {
	// Return the 0-based indices of the two numbers that add up to target
	return nil
}$T$);

-- ── Templates: Problem 2 — FizzBuzz ────────────────────────────────────────

INSERT INTO problem_templates (problem_id, language, template_code) VALUES
(2, 'python', $T$def solve(n: int) -> str:
    # Return FizzBuzz 1..n as a newline-joined string
    lines = []
    for i in range(1, n + 1):
        pass  # add your logic
    return '\n'.join(lines)$T$),
(2, 'javascript', $T$function solve(n) {
    // Return FizzBuzz 1..n as a newline-joined string
    const lines = [];
    for (let i = 1; i <= n; i++) {
        // add your logic
    }
    return lines.join('\n');
}$T$),
(2, 'typescript_v6', $T$function solve(n: number): string {
    // Return FizzBuzz 1..n as a newline-joined string
    const lines: string[] = [];
    for (let i = 1; i <= n; i++) {
        // add your logic
    }
    return lines.join('\n');
}$T$),
(2, 'go', $T$func solve(n int) string {
	// Return FizzBuzz 1..n as a newline-joined string
	lines := make([]string, 0, n)
	for i := 1; i <= n; i++ {
		// add your logic
	}
	return strings.Join(lines, "\n")
}$T$);

-- ── Templates: Problem 3 — Reverse String ──────────────────────────────────

INSERT INTO problem_templates (problem_id, language, template_code) VALUES
(3, 'python', $T$def solve(s: str) -> str:
    pass$T$),
(3, 'javascript', $T$function solve(s) {
    return '';
}$T$),
(3, 'typescript_v6', $T$function solve(s: string): string {
    return '';
}$T$),
(3, 'go', $T$func solve(s string) string {
	return ""
}$T$);

-- ── Templates: Problem 4 — Valid Parentheses ───────────────────────────────

INSERT INTO problem_templates (problem_id, language, template_code) VALUES
(4, 'python', $T$def solve(s: str) -> bool:
    pass$T$),
(4, 'javascript', $T$function solve(s) {
    return false;
}$T$),
(4, 'typescript_v6', $T$function solve(s: string): boolean {
    return false;
}$T$),
(4, 'go', $T$func solve(s string) bool {
	return false
}$T$);

-- ── Templates: Problem 5 — Maximum Subarray ────────────────────────────────

INSERT INTO problem_templates (problem_id, language, template_code) VALUES
(5, 'python', $T$def solve(nums: list[int]) -> int:
    pass$T$),
(5, 'javascript', $T$function solve(nums) {
    return 0;
}$T$),
(5, 'typescript_v6', $T$function solve(nums: number[]): number {
    return 0;
}$T$),
(5, 'go', $T$func solve(nums []int) int {
	return 0
}$T$);

-- ── Interface & Templates: Problem 46 — Find All Anagrams in a String ───────

UPDATE problems SET
    interface_json = $JSON${"function_name":"solve","input_mode":"platform_wrapper","parser_version":1,"arguments":[{"name":"s","type":"string","line":0},{"name":"p","type":"string","line":1}],"return":{"type":"int[]","format":"space-separated"}}$JSON$::jsonb
WHERE id = 46;

INSERT INTO problem_templates (problem_id, language, template_code) VALUES
(46, 'python', $T$def solve(s: str, p: str) -> list[int]:
    # Return a list of all start indices of p's anagrams in s
    return []$T$),
(46, 'javascript', $T$function solve(s, p) {
    // Return an array of all start indices of p's anagrams in s
    return [];
}$T$),
(46, 'typescript_v6', $T$function solve(s: string, p: string): number[] {
    // Return an array of all start indices of p's anagrams in s
    return [];
}$T$),
(46, 'go', $T$func solve(s string, p string) []int {
    // Return a slice of all start indices of p's anagrams in s
    return nil
}$T$)
ON CONFLICT (problem_id, language) DO UPDATE SET template_code = EXCLUDED.template_code;

