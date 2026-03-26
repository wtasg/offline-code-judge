# big file of leetcodes

## 0s

### [1. Two Sum](https://leetcode.com/problems/two-sum/)

```typescript
function twoSum(nums: number[], target: number): number[] {
    const seen = new Map<number, number>();
    for (let i = 0; i < nums.length; i++) {
        const diff = target - nums[i];
        if (seen.has(diff)) {
            return [seen.get(diff), i];
        }
        seen.set(nums[i], i);
    }
    return [-1, -1];
};
```

### [2. Add Two Numbers](https://leetcode.com/problems/add-two-numbers/)

```typescript
function addTwoNumbers(l1: ListNode | null, l2: ListNode | null): ListNode | null {
    const root = new ListNode();
    let tmp = root;
    let prev = null;
    let carry = 0;
    while (l1 && l2) {
        let v1 = l1.val;
        let v2 = l2.val;
        let sum = v1 + v2 + carry;
        carry = Math.floor(sum / 10);
        tmp.val = sum % 10;
        tmp.next = new ListNode();
        prev = tmp;
        tmp = tmp.next;
        l1 = l1.next;
        l2 = l2.next;
    }
    while (l1) {
        let v1 = l1.val;
        let sum = v1 + carry;
        carry = Math.floor(sum / 10);
        tmp.val = sum % 10;
        tmp.next = new ListNode();
        prev = tmp;
        tmp = tmp.next;
        l1 = l1.next;

    }
    while (l2) {
        let v2 = l2.val;
        let sum = v2 + carry;
        carry = Math.floor(sum / 10);
        tmp.val = sum % 10;
        tmp.next = new ListNode();
        prev = tmp;
        tmp = tmp.next;
        l2 = l2.next;
    }

    if (carry) {
        tmp.val = carry;
        tmp.next = null;
    } else {
        prev.next = null;
    }
    return root;
};
```

### 4. find median sorted arrays | hard

```javascript

/**
 * @param {number[]} nums1
 * @param {number[]} nums2
 * @return {number}
 */
var findMedianSortedArrays = function(nums1, nums2) {
    const l1 = nums1.length;
    const l2 = nums2.length;
    const out = [];

    let i1 = 0, i2 = 0;
    while(i1 < l1 && i2 < l2) {
        if(nums1[i1] < nums2[i2]) {
            out.push(nums1[i1]);
            i1++;
        } else {
            out.push(nums2[i2]);
            i2++;
        }
    }
    while(i1 < l1) {
        out.push(nums1[i1]);
        i1++;
    }
    while(i2 < l2) {
        out.push(nums2[i2]);
        i2++;
    }
    const len = out.length;
    // console.log({out, len});
    if(len%2 === 0) {
        return Math.round(out[Math.floor(len/2)] + out[Math.floor(len/2) - 1])/2;
    } else {
        return out[Math.floor(len/2)];
    }
};

```

### [5. Longest Palindromic Substring](https://leetcode.com/problems/longest-palindromic-substring/)

[5.longest-palindromic-substring](scratches/leetcode-premium/microsoft/array-and-strings/5.longest-palindromic-substring.md)

```typescript
// 2026.02.25 LOL, do not do this. | 32% 
function longestPalindrome(s: string): string {
    let max = 0;
    let str = "";

    for (let i = 0; i < s.length; i++) {
        let curr = 1;
        let st = s[i];
        let offset = 1;
        while (i - offset >= 0 && i + offset < s.length && s[i - offset] === s[i + offset]) {
            st = s[i - offset] + st + s[i - offset];
            curr += 2;
            offset++;
        }
        if (max < curr) {
            max = curr;
            str = st;
        }

        if (s[i] === s[i + 1]) {
            st = s[i] + s[i];
            curr = 2;
            offset = 1;
            while (i - offset >= 0 && i + offset < s.length && s[i - offset] === s[i + 1 + offset]) {
                st = s[i - offset] + st + s[i - offset];
                curr += 2;
                offset++;
            }
            if (max < curr) {
                max = curr;
                str = st;
            }

        }
    }

    return str;
}
```


### [6. Zigzag Conversion](https://leetcode.com/problems/zigzag-conversion/)

```typescript
function convert(s: string, numRows: number): string {
    if (numRows <= 1 || s.length <= numRows) {
        return s;
    }

    const rows = Array(numRows).fill("");

    let dir = 1, row = 0;
    for (const ch of s) {
        rows[row] += ch;
        if (row === 0) {
            dir = 1;
        }
        if(row === (numRows - 1)) {
            dir = -1;
        }

        row += dir;
    }
    return rows.join("");
}
```

### [7. Reverse Integer](https://leetcode.com/problems/reverse-integer/)

```typescript
function reverse(x: number): number {
    let sign = x < 0 ? -1 : 1;
    let ys = (x * sign).toString().split("");
    let sy = ys.reverse().join("");
    let n = parseInt(sy) * sign;
    return n > ((2 ** 31) - 1) ? 0 : n < (-1 * 2 ** 31) ? 0 : n;
}
```


### 13. Roman to integer | easy

```javascript
const map = {
    I: 1,
    V: 5,
    X: 10,
    L: 50,
    C: 100,
    D: 500,
    M: 1000
};

/**
 * @param {string} s
 * @return {number}
 */
var romanToInt = function(s) {
    if(!s || s.length === 0) {
        return 0;
    }
    if(s.length === 1) {
        return map[s[0]];
    }
    const sa = s.split('');
    let num = 0;
    for(let i = 0; i < sa.length; i++) {
        const ch = sa[i];
        switch(ch) {
            case 'V':
            case 'L':
            case 'D':
            case 'M':
                num += map[ch];
                break;
            case 'I': {
                if(i === sa.length - 1) {
                    num += map[ch];
                    break;
                }
                const nch = sa[i+1];
                switch(nch) {
                    case 'V':
                        num += 4;
                        i++;
                        break;
                    case 'X':
                        num += 9;
                        i++;
                        break;
                    default:
                        num += 1;
                        break;
                }
                break;
            }
            case 'X': {
                if(i === sa.length - 1) {
                    num += map[ch];
                    break;
                }
                const nch = sa[i+1];
                switch(nch) {
                    case 'L':
                        num += 40;
                        i++;
                        break;
                    case 'C':
                        num += 90;
                        i++;
                        break;
                    default:
                        num += 10;
                        break;
                }
                break;
            }
            case 'C': {
                if(i === sa.length - 1) {
                    num += map[ch];
                    break;
                }
                const nch = sa[i+1];
                switch(nch) {
                    case 'D':
                        num += 400;
                        i++;
                        break;
                    case 'M':
                        num += 900;
                        i++;
                        break;
                    default:
                        num += 100;
                        break;
                }
                break;
            }
        }
    }
    return num;
};
```

### [20. Valid Parentheses](https://leetcode.com/problems/valid-parentheses/)

```typescript
// 2026.02.20
function isValid(s: string): boolean {
    if (s.length % 2 !== 0) {
        return false;
    }
    let open = 0;
    const map = {
        ")": "(", "}": "{", "]": "["
    };
    const stack = [];
    for (let i = 0; i < s.length; i++) {
        if ("({[".includes(s[i])) {
            stack.push(s[i]);
            open++;
            continue;
        }
        const popped = stack.pop();
        if (popped !== map[s[i]] || open < 0) {
            return false;
        }
        open--;
    }
    return open === 0;
};
```

### 36 valid sudoku

```javascript
/**
 * 2023.08.31
 * @param {character[][]} board
 * @return {boolean}
 */
var isValidSudoku = function(board) {
    toString(board);
    const len = board.length;
    let valid = true;
    for(let i = 0; i < len && valid; i++) {
        valid = valid && isValidRow(board, i) && isValidColumn(board, i);
    }

    for(let i = 0; i < 3 && valid; i++) {
        for(let j = 0; j < 3 && valid; j++) {
            valid = valid && isValid9(board, i, j);
        }
    }
    return valid;
};

function isValidRow(board, row) {
    const len = board.length;
    const s = new Set();
    for(let i = 0; i < len; i++) {
        const n = board[row][i];
        if(!isNum(n)) {
            continue
        }
        if(s.has(n)) {
            return false;
        }
        s.add(n);
    }
    return true;
}

function isValidColumn(board, col) {
    const len = board.length;
    const s = new Set();
    for(let i = 0; i < len; i++) {
        const n = board[i][col];
        if(!isNum(n)) {
            continue
        }
        if(s.has(n)){
            return false;
        }
        s.add(n);
    }
    return true;
}

function isValid9(board, x, y) {
    const s = new Set();
    const r = x * 3;
    const c = y * 3;
    for(let i = r; i < r + 3; i++) {
        for(let j = c; j < c + 3; j++) {
            const n = board[i][j];
            if(!isNum(n)) {
                continue
            }
            if(s.has(n)) {
                return false;
            }
            s.add(n);
            console.log({x, y, i, j, s});
        }
    }
    return true;
}

function isNum(x) {
    return x >= '0' && x <= '9';
}

function toString(board) {
    const len = board.length;
    for(let i = 0; i < len; i++) {
        let s = '';
        for(let j = 0; j < len; j++) {
            s += board[i][j].padStart(3, ' ');
        }
        console.log(s);
    }
}
```

### [41. First Missing Positive](https://leetcode.com/problems/first-missing-positive/)  | hard

```typescript
function firstMissingPositive(nums: number[]): number {
    const n = nums.length;

    for (let i = 0; i < n; i++) {
        while (nums[i] > 0 && nums[i] <= n && nums[nums[i] - 1] !== nums[i]) {
            [nums[nums[i] - 1], nums[i]] = [nums[i], nums[nums[i] - 1]];
        }
    }

    for (let i = 0; i < n; i++) {
        if (nums[i] !== i + 1) {
            return i + 1;
        }
    }

    return n + 1;
};
```

### 70. climbing stairs | easy

There is one way to climb one stair. There are two ways to climb two stairs: 1 + 1 and 2 => 2.
The number of ways to reach third stair is number of ways to reach second stair and first stair, because you can take 1 step or 2 steps.

```typescript
function climbStairs(n: number): number {
    const steps = [1, 2];
    for (let i = 2; i <= n; i++) {
        steps[i] = steps[i - 1] + steps[i - 2];
    }
    return steps[n - 1];
};
```

### 77. combinations | medium

```javascript
/**
 * 
 * @param {number} n 1<=n<=20
 * @param {number} k 1<=k<=n
 * @return {number[][]}
 */
var combine = function(n, k) {
    const combinations = [];
    for(let i = 1; i <= n; i++) {
        combination(n, k, [i], combinations);
    }
    return combinations;
};

function combination(n, k, comb, combinations) {
    if(comb.length === k) {
        combinations.push(comb);
        return;
    }
    for(let i = comb[comb.length - 1] + 1; i <= n; i++) {
        combination(n, k, [...comb, i], combinations);
    }
}

```

### [79. Word Search](https://leetcode.com/problems/word-search/)

#techniques/dfs #ds/matrix

```typescript
function exist(board: string[][], word: string): boolean {
    const rows = board.length;
    const cols = board[0].length;
    let found = false;
    for (let i = 0; i < rows && !found; i++) {
        for (let j = 0; j < cols && !found; j++) {
            if (board[i][j] === word[0]) {
                found = dfs(i, j, 0);
            }
        }
    }

    function dfs(i, j, searchIndex) {
        if (word.length === searchIndex) {
            return true;
        }
        if (i < 0 || j < 0 || i >= rows || j >= cols || word[searchIndex] !== board[i][j]) {
            return false;
        }
        searchIndex++;

        const tmp = board[i][j];
        board[i][j] = "$";
        const out = dfs(i + 1, j, searchIndex) ||
            dfs(i - 1, j, searchIndex) ||
            dfs(i, j + 1, searchIndex) ||
            dfs(i, j - 1, searchIndex);
        board[i][j] = tmp;

        return out;
    }

    return found;
};

```

### 82. Remove Duplicates from Sorted List II

2023.10.25 - medium

```javascript

function deleteDuplicates(head) {
    if(!head || !head.next) {
        return head;
    }
    let fake = new ListNode(0);
    fake.next = head;
    let tmp = fake;
    while(tmp && tmp.next && tmp.next.next) {
        let nxt = tmp.next;
        if(nxt.val === nxt.next.val) {
            while(nxt && nxt.next && nxt.val === nxt.next.val) {
                nxt = nxt.next;
            }
            tmp.next = nxt.next;
        } else {
            tmp = nxt;
        }
    }
    return fake.next;
}
```

### 83. Remove Duplicates from Sorted List

2023.10.25 - easy

```javascript
function deleteDuplicates(head) {
    if(!head || !head.next) {
        return head;
    }

    let tmp = head;
    while(tmp) {
        let nxt = tmp.next;
        while(nxt && tmp.val === nxt.val) {
            nxt = nxt.next;
        }
        tmp.next = nxt;
        tmp = nxt;
    }
    return head;
};

```

### [94. Binary Tree Inorder Traversal](https://leetcode.com/problems/binary-tree-inorder-traversal/)

```typescript
// 2026.02.24
function inorderTraversal(root: TreeNode | null): number[] {
    const values = [];
    function descend(node) {
        if (!node) { return; }
        descend(node.left);
        values.push(node.val);
        descend(node.right);
    }
    descend(root);
    return values;
};
```

```javascript
// Using Stack
var inorderTraversal = function(root) {
    if(root === null) {
        return [];
    }
    const lstack = [];
    const rstack = [];
    const out = [];
    lstack.push(root);
    while(lstack.length > 0 || rstack.length > 0) {
        if(lstack.length > 0) {
            const c = lstack.pop();
            rstack.push(c);
            if(c.left) {
                lstack.push(c.left);
                continue;
            }
        }
        if(rstack.length > 0) {
            const c = rstack.pop();
            out.push(c.val);
            if(c.right) {
                lstack.push(c.right);
            }
        }
    }
    return out;
};
```

### [98. Validate Binary Search Tree](https://leetcode.com/problems/validate-binary-search-tree/)

```typescript
function isValidBST(root: TreeNode | null): boolean {
    function descend(node, min, max) {
        if (!node) { return true; }
        if (node.val <= min || node.val >= max) { return false; }
        return descend(node.left, min, node.val) && descend(node.right, node.val, max);
    }
    return descend(root, -Infinity, Infinity);
};

function isValidBST(root: TreeNode | null): boolean {
    let prev = null
    let valid = true;
    function inorder(node) {
        if (!node || !valid) { return; }
        inorder(node.left);
        if (prev !== null && prev >= node.val) {
            valid = false;
            return false;
        }
        prev = node.val;
        inorder(node.right);
    }
    inorder(root);
    return valid;
};
```

### [99. Recover Binary Search Tree](https://leetcode.com/problems/recover-binary-search-tree/)

```typescript
function recoverTree(root: TreeNode | null): void {
    let first = null, second = null, prev = null;

    function inorder(node) {
        if (!node) { return; }
        inorder(node.left);

        if (prev && prev.val > node.val) {
            if (!first) {
                first = prev;
            }
            second = node;
        }

        prev = node;
        inorder(node.right);
    }

    inorder(root);

    if (first && second) {
        const tmp = first.val;
        first.val = second.val;
        second.val = tmp;
    }
};
```

### 202 Happy number

2023.10.17 - easy

Write an algorithm to determine if a number n is happy.

A happy number is a number defined by the following process:

- Starting with any positive integer, replace the number by the sum of the squares of its digits.
- Repeat the process until the number equals 1 (where it will stay), or it loops endlessly in a cycle which does not include 1.
- Those numbers for which this process ends in 1 are happy.

Return true if n is a happy number, and false if not.

```javascript
/**
 * @param {number} n
 * @return {boolean}
 */
var isHappy = function(n, seen = []) {
    if(n === 1) {
        return true;
    }
    const nstr = n.toString();
    const nn = nstr.split('').reduce((a, c) => a + Math.pow(parseInt(c), 2), 0);
    if(seen[nn]) {
        return false;
    }
    seen[nn] = true;
    return isHappy(nn, seen);
};
```

### 258 Add Digits

2023.10.17 - easy

```javascript
/**
 * @param {number} num
 * @return {number}
 */
var addDigits = function(num) {
    const numStr = num.toString();
    const len = numStr.length;
    if(len < 2) {
        return num;
    }
    const n = numStr.split('').reduce((a, c) => a + parseInt(c), 0);
    return addDigits(n);
};
```

### 260. Single Number III

2023.10.25 - medium

```javascript
/**
 * @param {number[]} nums
 * @return {number[]}
 */
function singleNumber(nums) {
    if(nums.length === 2) {
        return nums;
    }
    nums = nums.sort();
    const out = [];
    for(let i = 0; i < nums.length; i += 1) {
        let a = nums[i];
        let b = nums[i+1];
        let c = a ^ b;
        if (c === 0) {
            i += 1;
        } else {
            out.push(a);
        }
    }
    return out;
}
```

### Merge two arrays

```javascript

/**
 * @param {number[]} nums1 has extra space (m-n) at the end
 * @param {number} m number of elements in num1s
 * @param {number[]} nums2
 * @param {number} n number of elements in nums2
 * @return {void} Do not return anything, modify nums1 in-place instead.
 */
var merge = function (nums1, m, nums2, n) {
    let writeIndex = m + n - 1;
    let mi = m - 1;
    let ni = n - 1;
    while (ni >= 0) {
        if (nums1[mi] > nums2[ni]) {
            nums1[writeIndex] = nums1[mi];
            nums1[mi] = -Infinity; // this can be avoided with a check in if: if(mi >= 0 && nums1[mi] > nums2[ni])
            writeIndex--;
            mi--;
        } else {
            nums1[writeIndex] = nums2[ni];
            writeIndex--;
            ni--;
        }
    }
};

```

```cpp
class Solution {
public:
    void merge(vector<int>& nums1, int m, vector<int>& nums2, int n) {
        int wi = m + n - 1;
        int mi = m - 1;
        int ni = n - 1;
        while(ni >= 0) {
            if(mi >= 0 && nums1[mi] > nums2[ni]) {
                nums1[wi--] = nums1[mi--];
            } else {
                nums1[wi--] = nums2[ni--];
            }
        }
    }
}
```

```python
class Solution:
    def merge(self, nums1: List<int>, m: int, nums2: List<int>, n: int) -> None:
        for i in range(n):
            nums1[i + m] = nums2[i]
        nums1.sort()
```

```python
class Solution:
    def merge(self, nums1: List<int>, m: int, nums2: List<int>, n: int) -> None:
        wi = m + n - 1
        mi = m - 1;
        ni = n - 1;
        while(ni >= 0):
            if(mi >=0 and nums1[mi] > nums2[ni]):
                nums1[wi] = nums1[mi]
                mi -= 1
                wi -= 1
            else:
                nums1[wi] = nums2[ni]
                ni -= 1
                wi -= 1

```

### length of last word

```javascript
/**
 * @param {string} s input string; 
 * @return {number} count: anything that is not space contributes to it.
 */
var lengthOfLastWord = function(s) {
    const len = s.length;
    if(len === 0) {
        return 0;
    }
    if(len === 1) {
        return s[0] === " " ? 0 : 1;
    }
    let li = len - 1;
    while(li >= 0 && s[li] === " ") {
        li--;
    }
    let count = 0;
    while(li >= 0 && s[li] !== " ") {
        li--;
        count++;
    }
    return count;
};
```

```cpp
class Solution {
public:
    int lengthOfLastWord(string s) {
        int len = s.length();
        if(len == 0) {
            return 0;
        }
        if(len == 1) {
            return (s[0] == ' ') ? 0 : 1;
        }
        int li = len - 1;
        while(li >= 0 && s[li] == ' ') {
            li--;
        }
        int count = 0;
        while(li >= 0 && s[li] != ' ') {
            count++;
            li--;
        }
        return count;
    }
};
```

```c
int lengthOfLastWord(char * s){
    int count = 0;
    int i = strlen(s) - 1;
    while(i >= 0 && s[i] == ' '){
        i--;
    }
    while(i >= 0 && s[i] != ' ') { 
        i--;
        count++;
    }
    return count;
}
```

```python
class Solution:
    def length_of_last_word(self, s: String) -> int:
        return len(s.strip().split(' ')[-1])
```

```javascript
var lengthOfLastWord = function(s) {
    return s.trim().split(' ').pop().length;
};
```

```javascript
const lengthOfLastWord = s => s.split(' ').filter(x => x).pop().length;
```

Questions for c++:

1. How to split a string?
2. How to filter an array?
3. How to get the last element of a vector?

```c++
class Solution:
public:
// Split a string
    vector<string> split(string s, char delimiter) {
        vector<string> result;
        stringstream ss(s);
        string token;
        while(getline(ss, token, delimiter)) {
            result.push_back(token);
        }
        return result;
    }
    
// filter a vector<string> to remove empty strings
    vector<string> filter(vector<string> v) {
        vector<string> result;
        for(string s : v) {
            if(s != "") {
                result.push_back(s);
            }
        }
        return result;
    }
};
```

## trap water

```javascript
/**
 * @param {number[]} height
 * @return {number}
 */
var trap = function(height) {
        const len = height.length;
        if(len <= 1) {
            return 0;
        }

        const lmax = [];
        const rmax = [];
        const lrmin = [];
        const minvdiff = [];
        lmax[0] = height[0];
        rmax[len - 1] = height[len - 1];
        console.log({rmax})
        for(let i = 1; i < len; i++) {
            lmax[i] = Math.max(lmax[i - 1], height[i]);
        }
        for(let i = len - 2; i >= 0; i--) {
            rmax[i] = Math.max(rmax[i + 1], height[i]);
        }
        for(let i = 0; i < len; i++) {
            lrmin[i] = Math.min(lmax[i], rmax[i]);
        }
        for(let i = 0; i < len; i++) {
            minvdiff[i] = lrmin[i] - height[i];
        }
    console.log({height, lmax, rmax, lrmin, minvdiff});
    return minvdiff.reduce((a, c) => a + c, 0);
};


/**
 * @param {number[]} height
 * @return {number}
 */
var trap = function(height) {
    const len = height.length;
    if(len <= 2) {
        return 0;
    }

    const lmax = [];
    const rmax = [];
    const lrmin = [];
    const minvdiff = [];
    lmax[0] = height[0];
    rmax[len - 1] = height[len - 1];
    console.log({rmax})
    for(let i = 1; i < len; i++) {
        lmax[i] = Math.max(lmax[i - 1], height[i]);
    }
    for(let i = len - 2; i >= 0; i--) {
        rmax[i] = Math.max(rmax[i + 1], height[i]);
    }
    for(let i = 0; i < len; i++) {
        lrmin[i] = Math.min(lmax[i], rmax[i]);
    }
    for(let i = 0; i < len; i++) {
        minvdiff[i] = lrmin[i] - height[i];
    }
    console.log({height, lmax, rmax, lrmin, minvdiff});
    return minvdiff.reduce((a, c) => a + c, 0);
};



/**
 * @param {number[]} height
 * @return {number}
 */
var trap = function(height) {
    const len = height.length;
    if(len <= 2) {
        return 0;
    }

    const lmax = [];
    const rmax = [];
    const lrmin = [];
    const minvdiff = [];
    lmax[0] = height[0];
    rmax[len - 1] = height[len - 1];
    console.log({rmax})
    for(let i = 1; i < len; i++) {
        lmax[i] = Math.max(lmax[i - 1], height[i]);
    }
    for(let i = len - 2; i >= 0; i--) {
        rmax[i] = Math.max(rmax[i + 1], height[i]);
    }
    for(let i = 0; i < len; i++) {
        lrmin[i] = Math.min(lmax[i], rmax[i]);
        minvdiff[i] = lrmin[i] - height[i];
    }
    console.log({height, lmax, rmax, lrmin, minvdiff});
    return minvdiff.reduce((a, c) => a + c, 0);
};




/**
 * @param {number[]} height
 * @return {number}
 */
var trap = function(height) {
    const len = height.length;
    if(len <= 2) {
        return 0;
    }

    const lmax = [];
    const rmax = [];
    let sum = 0;
    lmax[0] = height[0];
    rmax[len - 1] = height[len - 1];
    for(let i = 1; i < len; i++) {
        lmax[i] = Math.max(lmax[i - 1], height[i]);
    }
    for(let i = len - 2; i >= 0; i--) {
        rmax[i] = Math.max(rmax[i + 1], height[i]);
    }
    for(let i = 0; i < len; i++) {
        sum += ((Math.min(lmax[i], rmax[i])) - height[i]);
    }
    return sum;
};
```

A little different logic.

```javascript
function trap(heights) {
    let ri = heights.length - 1;
    let li = 0;
    let water = 0;
    let tallest = 0;
    while(li < ri) {
        let lower = heights[li] < heights[ri] ? heights[li++] : heights[ri--];
        tallest = Math.max(tallest, lower);
        water += tallest - lower;
    }
    return water;
}

```

## 135. candy

```javascript

/**
 * @param {number[]} ratings
 * @return {number}
 */
var candy = function(ratings) {
    const len = ratings.length;
    if(len < 2) {
        return 1;
    }
    const left = ratings.map(_ => 1);
    const right = ratings.map(_ => 1);
    const out = [];
    for(let i = 1; i < len; i++) {
        if((ratings[i] > ratings[i-1])) {
            left[i] = left[i - 1] + 1;
        }
    }
    for(let i = len - 2; i >= 0; i--) {
        if((ratings[i] > ratings[i+1])) {
            right[i] = right[i + 1] + 1;
        }
    }
    console.log({left, right, out})
    for(let i = 0; i < len; i++) {
        out[i] = Math.max(left[i], right[i]);
    }
    return out.reduce((a, c) => a + c, 0);
};

```

## Maximal square

```javascript

/** This throws TLE for the large input
 * @param {character[][]} matrix
 * @return {number}
 */
var maximalSquare = function(matrix) {
    const rows = matrix.length;
    if(rows  === 0) {
        return 0;
    }
    const cols = matrix[0].length;
    if(cols === 0) {
        return 0;
    }
    let max = 0;
    for(let i = 0; i < rows; i++) {
        for(let j = 0; j < cols; j++) {
            if(matrix[i][j] === "1"){
                max = Math.max(max, calc(matrix, i, j, rows, cols));
                console.log(max);          
            }
        }
    }
    return max * max;
}

function calc(matrix, a, b, rows, cols) {
    if(a >= rows || b >= cols) {
        return 0;
    }
    if(matrix[a][b] === "1") {
        return 1 + Math.min(
            (Math.min
                (calc(matrix, a + 1, b, rows, cols), 
                    calc(matrix, a + 1, b + 1, rows, cols)
                )
            ), 
            calc(matrix, a, b+1, rows, cols)
        );
    } else {
        return 0;
    }
}

```

```javascript
/** This works! though slow, but on par with javascript.
 * @param {character[][]} matrix
 * @return {number}
 */
var maximalSquare = function(matrix) {
    const rows = matrix.length;
    if(rows  === 0) {
        return 0;
    }
    const cols = matrix[0].length;
    if(cols === 0) {
        return 0;
    }
    let max = 0;
    const cache = new Array(rows).fill(_ => 0).map(_ => new Array(cols).fill(_ => 0).map(_ => null));
    for(let i = 0; i < rows; i++) {
        for(let j = 0; j < cols; j++) {
            if(matrix[i][j] === "1"){
                max = Math.max(max, calc(matrix, i, j, rows, cols, cache));
                console.log(max);          
            }
        }
    }
    return max * max;
}

function calc(matrix, a, b, rows, cols, cache) {
    if(a >= rows || b >= cols) {
        return 0;
    }
    if(cache[a][b] !== null) {
        return cache[a][b];
    }
    if(matrix[a][b] === "1") {
        cache[a][b] = 1 + Math.min(
            (Math.min
                (calc(matrix, a + 1, b, rows, cols, cache), 
                    calc(matrix, a + 1, b + 1, rows, cols, cache)
                )
            ), 
            calc(matrix, a, b+1, rows, cols, cache)
        );
    } else {
        cache[a][b] = 0
    }
    return cache[a][b];
}
```

## 14. Longest common prefix | easy

```javascript

/**
 * @param {string[]} strs
 * @return {string}
 */
var longestCommonPrefix = function(strs) {
    const len = strs.length;
    if(len === 0) {
        return "";
    }
    if(len === 1) {
        return strs[0];
    }
    if(strs.some(str => str.length === 0)) {
        return "";
    }
    strs.sort((a, b) => a.length - b.length);
    const shortest = strs[0];
    let max = 0;
    let matches = true;
    for(let charIndex = 0; charIndex < shortest.length && matches; charIndex++) {
        let ch = shortest[charIndex];
        matches = matches && strs.every(str => str[charIndex] === ch);
        if(matches) {
            max++;
        }
    }
    return shortest.slice(0, max);
};


```

## 392. isSubsequence | easy

```javascript

/**
 * @param {string} s
 * @param {string} t
 * @return {boolean}
 */
var isSubsequence = function(s, t) {
    if(s.length > t.length) {
        return false;
    }
    if((s.length === 0 && t.length > 0) || (s.length === 0 && t.length === 0)) {
        return true;
    }
    let si = 0, ti = 0;
    let matched = 0;
    while(si < s.length && ti < t.length) {
        if(s[si] === t[ti]) {
            // console.log(si, s[si], ti, t[ti]);
            si++;
            ti++;
            matched++;
        } else {
            while(t[ti] !== s[si] && ti < t.length) {
                ti++;
            }
        }
    }
    return si === s.length && matched === s.length;
};

```

## Repeated substring pattern | 459 easy

```javascript
/**
 * @param {string} s
 * @return {boolean}
 */
var repeatedSubstringPattern = function(s) {
    const len = s.length;
    if(!s || len === 0) {
        return false;
    }
    if(len === 1) {
        return false;
    }
    let found = false;
    for(let i = 1; i < len && !found; i++) {
        const str = s.slice(0, i);
        const repeated = str.repeat(Math.floor(len / i))
        found = repeated === s;
        // console.log({str, repeated, found});
    }
    return found;
};
```

## 476. find complement | easy

```javascript

/**
 * @param {number} num
 * @return {number}
 */
var findComplement = function(num) {
    const numbin = num.toString(2);
    const compbin = numbin.split("").map(i => parseInt(i) === 1 ? 0 : 1).join("");
    const comp = parseInt(compbin, 2);
    return comp;
};

```

## 39. combination sum | medium

```javascript

/**
 * @param {number[]} candidates
 * @param {number} target
 * @return {number[][]}
 */
var combinationSum = function(candidates, target) {
    candidates.sort((a, b) => a - b);
    let store = [];
    for(let i = 0; i < candidates.length; i++) {
        solve(candidates, target - candidates[i], store, [candidates[i]]);
    }
    store = store.map(s => s.sort((a, b) => a - b).join("_"));
    const set = new Set(store);
    // console.log({store, set});
    return Array.from(set).map(s => s.split("_"));
};

function solve(candidates, target, store = [], curr = []) {
    if(target === 0) {
        store.push(curr);
        return;
    }
    if(target < 0) {
        return;
    }
    for(let i = 0; i < candidates.length; i++) {
        solve(candidates, target - candidates[i], store, [...curr, candidates[i]]);
    }
} 

```

## level order traversal | 102 medium

```javascript
/**
 * Fails for [3,9,20,null,null,15,7, 1, 2, 3, 4, 5, 6]
 * Definition for a binary tree node.
 * function TreeNode(val, left, right) {
 *     this.val = (val===undefined ? 0 : val)
 *     this.left = (left===undefined ? null : left)
 *     this.right = (right===undefined ? null : right)
 * }
 */
/**
 * @param {TreeNode} root
 * @return {number[][]}
 */
var levelOrder = function(root) {
    if(!root) {
        return [];
    }
    const q = [root];
    const values = [];
    const out = [];
    lot(q, values);
    // console.log({q, values});
    for(let level = 0; values.length > 0; level++) {
        const leveledValues = values.splice(0, Math.pow(2, level));
        const filtered = leveledValues.filter(i => i > -Infinity);
        if(filtered.length > 0) {
            out.push([...filtered]);
        }
    }
    return out;
};

function lot(q, values) {
    if(q.length === 0) {
        return;
    }
    const node = q.shift();
    if(node !== null) {
        values.push(node.val);
    } else {
        // console.log("null");
        values.push(-Infinity);
    }
    if(node && node.left) q.push(node.left); else if(node) q.push(null);
    if(node && node.right) q.push(node.right); else if(node) q.push(null);
    lot(q, values);
}


/** similar result, a different, badly thought out logic
 * Definition for a binary tree node.
 * function TreeNode(val, left, right) {
 *     this.val = (val===undefined ? 0 : val)
 *     this.left = (left===undefined ? null : left)
 *     this.right = (right===undefined ? null : right)
 * }
 */
/**
 * @param {TreeNode} root
 * @return {number[][]}
 */
var levelOrder = function(root) {
    if(!root) {
        return [];
    }
    const q = [root];
    const values = [];
    const out = [];
    lot(q, values, 1, 0);
    console.log({q, values});
    for(let level = 0; values.length > 0; level++) {
        const leveledValues = values.splice(0, Math.pow(2, level));
        const filtered = leveledValues.filter(i => i > -Infinity);
        if(filtered.length > 0) {
            out.push([...filtered]);
        }
    }
    return out;
};

function lot(q, values, i , level) {
    if(q.length === 0) {
        return;
    }
    const node = q.shift();
    values[level * Math.pow(2, level) + i] = (node && node.val) || -Infinity;
    if(node && node.left) q.push(node.left); else if(node) q.push(null);
    if(node && node.right) q.push(node.right); else if(node) q.push(null);
    if(i === Math.pow(2, level)) {
        level++;
        i = 1;
    } else {
        i++;
    }
    lot(q, values, i, level);
}
```

```javascript
/**
 * 2023.08.30
 * Definition for a binary tree node.
 * function TreeNode(val, left, right) {
 *     this.val = (val===undefined ? 0 : val)
 *     this.left = (left===undefined ? null : left)
 *     this.right = (right===undefined ? null : right)
 * }
 */
/**
 * @param {TreeNode} root
 * @return {number[][]}
 */
var levelOrder = function(root) {
    if(!root) {
        return [];
    }
    let max = 0;
    let current = -1;
    const levels = {0: [root]};
    // console.log({max, current, levels});
    while(current < max) {
        current++;
        const nodes = levels[current];
        max = nodes.some(n => n !== null) ? max + 1 : max;
        // console.log({levels, nodes, current, max});
        levels[current] = nodes.map(n => n.val);
        if(current === max) {
            // console.log({levels, nodes, current, max});
            break;
        }
        const newNodes = [];
        nodes.forEach(n => {
            newNodes.push(n.left);
            newNodes.push(n.right);    
        });
        // console.log({newNodes, levels, max, current})
        levels[max] = newNodes.filter(i => i !== null);
    }
    return Object.values(levels).filter(i => i.length);

};
```

## 114. flatten | medium

Took 2 hours.

```javascript

/**
 * Definition for a binary tree node.
 * function TreeNode(val, left, right) {
 *     this.val = (val===undefined ? 0 : val)
 *     this.left = (left===undefined ? null : left)
 *     this.right = (right===undefined ? null : right)
 * }
 */
/**
 * @param {TreeNode} root
 * @return {void} Do not return anything, modify root in-place instead.
 */
var flatten = function(root) {
    if(!root) {
        return;
    }
    
    preOrderUpdate(root);

};

function preOrderUpdate(node) {
    if(!node) {
        return;
    }
    let tmp = node;
    const {left, right} = tmp;
    tmp.left = null;
    // console.log({node, tmp, left, right});
    if(left) {
        tmp.right = left;
        let t = tmp;
        while(t && t.right) {
            t = t.right;
        }
        t.right = right;
        preOrderUpdate(left);
    } else if(right) {
        tmp.right = right;
        preOrderUpdate(right);
    }
}

```

Redid the code:

```javascript
/**
 * Definition for a binary tree node.
 * function TreeNode(val, left, right) {
 *     this.val = (val===undefined ? 0 : val)
 *     this.left = (left===undefined ? null : left)
 *     this.right = (right===undefined ? null : right)
 * }
 */
/**
 * @param {TreeNode} root
 * @return {void} Do not return anything, modify root in-place instead.
 */
var flatten = function(root) {
    if(!root) {
        return;
    }
    preOrderUpdate(root);
};

function preOrderUpdate(node) {
    if(!node) {
        return;
    }

    const {left, right} = node;
    node.left = left;
    
    if(left) {
        node.right = left;

        let tmp = left;
        while(tmp && tmp.right) {
            tmp = tmp.right;
        }
        tmp.right = right;
        
        preOrderUpdate(left);
    } else if(right) {
        node.right = right;
        
        preOrderUpdate(right);
    }
}
```

## Minimum costs using the train line | 2361 hard

```c++
class Solution {
    public:
        vector<long long> minimumCosts(vector<int>& regular, vector<int>& express, int expressCost) {
            int len = regular.size();
            if (len == 0) {
                return {};
            }

            std::vector<long long> ecosts(len + 1);
            std::vector<long long> rcosts(len + 1);
            std::vector<long long> costs(len + 1);
            costs[0] = 0;
            rcosts[0] = 0;
            ecosts[0] = expressCost;

            for (int i = 0; i < len; i++) {
                rcosts[i + 1] = std::min(rcosts[i] + regular[i], costs[i] + regular[i]);
                ecosts[i + 1] = std::min(ecosts[i] + express[i], 
                                    std::min(rcosts[i] + regular[i] + expressCost,
                                        rcosts[i] + express[i] + expressCost)
                                );
                costs[i + 1] = std::min(rcosts[i + 1], ecosts[i + 1]);
            }

            return std::vector<long long>(costs.begin() + 1, costs.end());
        }
};

```

```javascript

/**
 * @param {number[]} regular
 * @param {number[]} express
 * @param {number} expressCost
 * @return {number[]}
 */
var minimumCosts = function(regular, express, expressCost) {
    const len = regular.length;
    if(len === 0) {
        return [];
    }

    const ecosts = [];
    const rcosts = [];
    const costs = [];
    costs[0] = 0;
    rcosts[0] = 0;
    ecosts[0] = expressCost;
    console.log({regular, express});
    for(let i = 0; i < len; i++) {
        rcosts[i+1] = Math.min(rcosts[i] + regular[i], costs[i] + regular[i]);
        ecosts[i+1] = Math.min(
            ecosts[i] + express[i],
            Math.min(rcosts[i] + regular[i] + expressCost,
                        rcosts[i] + express[i] + expressCost)
        );
        costs[i+1] = Math.min(rcosts[i+1], ecosts[i+1]);
        console.log({rcosts, ecosts, costs});
    }
    return costs.slice(1);
};


```

## Generate ascii characters strings in increasing order of bits count: n

...Because you are sorting the values... ha!

```javascript
function codes(n) {
    let out = ['0', '1'];
    for(let i = 1; i < n; i++) {
        const tmp = [];
        tmp.push(...out.map(v => `${v}${i%2===0?1:0}`));
        tmp.push(...out.map(v => `${v}${i%2===0?0:1}`));
        out = tmp.sort();
    }
    return out;
}
```

## permutations | 46 medium

```javascript
// This is 2022.02.05 solution
function permute(nums) {
    if (nums.length <= 1) {
        return [nums];
    }
    if (nums.length === 2) {
        return [[...nums], [...nums.reverse()]];
    }
    return nums
        .map((currentNumber, index) => {
            const rest = [...nums.slice(0, index), ...nums.slice(index + 1)];
            return { currentNumber, restPermutations: permute(rest) };})
        .reduce((final, mapped) => {
            mapped.restPermutations.map((permutation) => {
                final.push([mapped.currentNumber, ...permutation]);
            });
            return final;
        }, []);
}
```

```javascript
/**
 * @param {number[]} nums
 * @return {number[][]}
 */
var permute = function(nums) {
    const len = nums.length;
    if(len === 0) {
        return [];
    }
    if(len === 1) {
        return [[nums[0]]];
    }
    if(len === 2) {
        const [a, b] = nums;
        return [[a, b], [b, a]];
    }
    const out = [];
    for(let i = 0; i < nums.length; i++) {
        const v = nums[i];
        const rest = [...nums.slice(0, i), ...nums.slice(i+1)];
        const permuted = permute(rest);
        const mapped = permuted.map(pa => ([v, ...pa]));
        out.push(...mapped);
    }
    return out;
};
```

```javascript
/**
 * @param {number[]} a
 * @return {number[][]}
 */
function permute(a) {
    if (a.length <= 1) {
        return [a];
    }
    if (a.length === 2) {
        return [[...a], [...a.reverse()]];
    }
    return a
        .map((v, i) => {
            const rest = [...a.slice(0, i), ...a.slice(i + 1)];
            return { v, ps: permute(rest) };})
        .reduce((acc, c) => {
            c.ps.map(p => {
                acc.push([c.v, ...p]);
            });
            return acc;
        }, []);
}

```

```javascript
/**
 * @param {number[]} a
 * @return {number[][]}
 */
function permute(a) {
    if (a.length <= 1) {
        return [a];
    }
    if (a.length === 2) {
        return [[...a], [...a.reverse()]];
    }
    return a
        .map((v, i) => {
            const rest = [...a.slice(0, i), ...a.slice(i + 1)];
            return { v, ps: permute(rest) };
        })
        .reduce((acc, {v, ps}) => {
            ps.forEach(p => acc.push([v, ...p]));
            return acc;
        }, []);
}
```

```python

class Solution:
    def permute(self, nums: List[int]) -> List[List[int]]:
        def backtrack(curr):
            if len(curr) == len(nums):
                ans.append(curr[:])
                return
        
            for num in nums:
                if num not in curr:
                    curr.append(num)
                    backtrack(curr)
                    curr.pop()
            
        ans = []
        backtrack([])
        return ans
        
```

```cpp
class Solution {
public:
    vector<vector<int>> permute(vector<int>& nums) {
        vector<vector<int>> ans;
        vector<int> curr = {};
        backtrack(curr, ans, nums);
        return ans;
    }
    
    void backtrack(vector<int>& curr, vector<vector<int>>& ans, vector<int>& nums) {
        if (curr.size() == nums.size()) {
            ans.push_back(curr);
            return;
        }
        
        for (int num: nums) {
            if (find(curr.begin(), curr.end(), num) == curr.end()) {
                curr.push_back(num);
                backtrack(curr, ans, nums);
                curr.pop_back();
            }
        }
    }
};
```

## permuteUnique | 47 medium

```javascript
// 2022.02.05 solution
var __spreadArray = (this && this.__spreadArray) || function (to, from, pack) {
    if (pack || arguments.length === 2) for (var i = 0, l = from.length, ar; i < l; i++) {
        if (ar || !(i in from)) {
            if (!ar) ar = Array.prototype.slice.call(from, 0, i);
            ar[i] = from[i];
        }
    }
    return to.concat(ar || Array.prototype.slice.call(from));
};

function permuteUnique(nums) {
    if (nums.length <= 1) {
        return [nums];
    }
    if (nums.length === 2 && nums[0] !== nums[1]) {
        return [__spreadArray([], nums, true), __spreadArray([], nums.reverse(), true)];
    }
    return nums
        .map(function (currentNumber, index) {
        var rest = __spreadArray(__spreadArray([], nums.slice(0, index), true), nums.slice(index + 1), true);
        return { currentNumber: currentNumber, restPermutations: permuteUnique(rest) };
    }).reduce(function (final, mapped) {
        mapped.restPermutations.map(function (permutation) {
            final.push(__spreadArray([mapped.currentNumber], permutation, true));
        });
        return final;
    }, [])
        .map(function (permutation) {
        var hash = permutation.join('-');
        return { hash: hash, permutation: permutation };
    })
        .reduce(function (a, c) {
        if (!a.some(function (i) { return i.join('-') === c.hash; })) {
            a.push(c.permutation);
        }
        return a;
    }, []);
}


/**
 * 2023.08.02 solution
 * @param {number[]} nums
 * @return {number[][]}
 */
var permuteUnique = function(nums) {
    return Array.from(new Set(permute(nums).map(p => p.join(',')))).map(s => s.split(','));
};

/**
 * from problem 46
 * @param {number[]} a
 * @return {number[][]}
 */
function permute(a) {
    if(a.length < 2) {
        return [a];
    }
    if(a.length < 3) {
        return [[...a], [...a.reverse()]];
    }
    return a.map((v, i) => {
        const rest = [...a.slice(0, i), ...a.slice(i+1)];
        return { v, ps: permute(rest) };
    })
        .reduce((acc, {v, ps}) => {
            ps.forEach(p => acc.push([v, ...p]));
            return acc;
        }, []);
};
```

## letter combinations | 17 medium

```javascript
// 2023.08.03 solution
const map = {
        2: "abc",
        3: "def",
        4: "ghi",
        5: "jkl",
        6: "mno",
        7: "pqrs",
        8: "tuv",
        9: "wxyz"
    };
    
/**
 * @param {string} digits
 * @return {string[]}
 */
var letterCombinations = function(digits) {
    if(!digits || typeof digits !== "string" || digits.length === 0) {
        return [];
    }

    const ds = digits.split('').map(i => +i);
    return solve(ds);
};

/**
 * @param {number[]} ds
 * @return {string[]}
 */
function solve(ds) {
    if(ds.length === 0) {
        return [];
    }
    if(ds.length === 1) {
        return map[ds[0]].split('');
    }

    const rest = solve(ds.slice(1)).filter(a => a.length > 0);

    const out = map[ds[0]].split('')
        .map(c => [...rest.map(r => [c, ...r].join(''))])
        .reduce((a, c) => a.concat(c), []);
    return out;
}

// 2022.02.09 solution
const MAP = [
    "abc",
    "def",
    "ghi",
    "jkl",
    "mno",
    "pqrs",
    "tuv",
    "wxyz"
].map(v => v.split(''));

/**
 * @param {string} digits
 * @return {string[]}
 */
function letterCombinations(digits) {
    if (digits.length === 0) {
        return [];
    }
    const current = parseInt(digits[0]);
    const out = [];
    MAP[current - 2].forEach(i => {
        const restCombinations = letterCombinations(digits.slice(1));
        if (restCombinations.length > 0) {
            restCombinations.forEach(ret => {
                out.push(i + ret);
            });
        } else {
            out.push(i);
        }
    });
    return out;
}
```

### topKFrequent | 347 medium

```javascript
/**
 * @param {number[]} nums
 * @param {number} k
 * @return {number[]}
 */
var topKFrequent = function(nums, k) {
    if(nums.length === 0) {
        return [];
    }
    if(nums.length === 1) {
        return [1];
    }
    const freq = {};
    nums.forEach(n => {
        freq[n] = (freq[n] || 0) + 1;
    });
    return Object.entries(freq)
        .sort((a, b) => b[1] - a[1])
        .slice(0, k)
        .map(kv => kv[0]);
};
```

### Array Prototype forEach | 2804 easy

```javascript
/**
 * @param {Function} callback
 * @param {Context} context
 */
Array.prototype.forEach = function(callback, context) {
    const len = this.length;
    for(let i = 0; i < len; i++) {
        callback.call(context, this[i], i, this);
    }
}


/**
 *  const arr = [1,2,3];
 *  const callback = (val, i, arr) => arr[i] = val * 2;
 *  const context = {"context":true};
 *
 *  arr.forEach(callback, context)
 *
 *  console.log(arr) // [2,4,6]
 */


Array.prototype.forEach = function(callback, context) {
    const len = this.length;
    if(!callback || typeof callback !== 'function' || !context || len === 0) {
        return;
    }
    for(let i = 0; i < len; i++) {
        callback.call(context, this[i], i, this);
    }
}

```

### Factorial generator | 2803 easy

```javascript

/**
 * @param {number} n
 * @yields {number}
 */
function* factorial(n) {
    if(n === 0) {
        return 1;
    }
    let f = 1;
    for(let i = 1; i < n; i++) {
        f *= i
        yield f;
    }
    return yield f * n;
};


/**
 * const gen = factorial(2);
 * gen.next().value; // 1
 * gen.next().value; // 2
 */


```

### Repeat string | 2796 easy

```javascript
String.prototype.replicate = function(times) {
    return Array(times).fill(this).join('');
}
```

### Create Object from Two Arrays | 2794 easy

```javascript
/** Keep first key/value pair if duplicate keys exist
 * @param {Array} keysArr
 * @param {Array} valuesArr
 * @return {Object}
 */
var createObject = function(keysArr, valuesArr) {
    const obj = {};
    const len = keysArr.length;
    for(let i = 0; i < len; i++) {
        if(Object.keys(obj).includes(keysArr[i])) {
            continue;
        }
        obj[keysArr[i]] = valuesArr[i];
    }
    return obj;
};
```

### Split strings by separator |  2788 easy

```javascript
/**
 * @param {string[]} words
 * @param {character} separator
 * @return {string[]}
 */
var splitWordsBySeparator = function(words, separator) {
    return words
        .map(word => word.split(separator).filter(i => i.length > 0))
        .reduce((a, c) => a.concat(c), []);
};

function split(str, sep) {
    const len = str.length;
    if(len === 0) {
        return [];
    }
    console.log({str, sep, len});
    const out = [];
    let tmp = "";
    for(let i = 0; i < len; i++) {
        const ch = str[i];
        if(ch === sep) {
            if(tmp.length > 0) {
                out.push(tmp);
            }
            console.log({tmp});
            tmp = "";
            continue;
        }
        tmp += ch;
    }
    if(str[str.length - 1] !== sep) {
        push(out, tmp);
    }
    return out;
}

function map(array, fn) {
    const len = array.length;
    if(len === 0) {
        return [];
    }
    const out = [];
    for(let i = 0; i < len; i++) {
        out[i] = fn(array[i], i, array);
    }
    return out;
}

function reduce(array, fn, initValue) {
    const len = array.length;
    if(len === 0) {
        return [];
    }
    let out = initValue;
    for(let i = 0; i < len; i++) {
        out = fn(out, array[i], i, array);
    }
    return out;
}

function push(array, value) {
    array[array.length] = value;
    return array;
}

function filter(array, predicate) {
    const len = array.length;
    if(len === 0) {
        return [];
    }
    const out = [];
    for(let i = 0; i < len; i++) {
        if(predicate(array[i], i, array)) {
            push(out, array[i]);
        }
    }
    return out;
}

function splitStrings(strs, sep) {
    return filter(map(strs, str => {
        const splat = split(str, sep);
        console.log({str, sep, splat});
        return splat;
    }),  i => i.length > 0);
}

function isArray(maybeArray) {
    return typeof maybeArray === 'object' && maybeArray.hasOwnProperty('length') && Object.prototype.toString.call(maybeArray) === '[object Array]';
}

function concat(a, c) {
    return isArray(c) ? [...a, ...c] : [...a, c];
}

/**
 * @param {string[]} words
 * @param {character} separator
 * @return {string[]}
 */
var splitWordsBySeparator = function(strings, separator) {
    const splitted = splitStrings(strings, separator);
    console.log({splitted});
    return reduce(splitted, (a, c) => concat(a, c), []);
};


```

### majorityElement | 169 easy

```javascript
/**
 * @param {number[]} nums
 * @return {number}
 */
var majorityElement = function(nums) {
    const freq = {};
    nums.forEach(n => {
        freq[n] = (freq[n] || 0) + 1;
    });
    return Object.entries(freq)
        .sort((a, b) => a[1] - b[1])
        .map(i => i[0])
        .pop();
};
```

Popping first should be better in terms of storage and speed.
This wasn't fast or memory efficient.

Using sort and returning at Math.floor(nums.length / 2):

```javascript
var majorityElement = function(nums) {
    const half = Math.floor(nums.length / 2);
    return nums.sort((a, b) => a - b)[half];
};
```

Using boyer-moore algorithm

```javascript
var majorityElement = function(nums) {
    const len = nums.length;
    if(len === 0) {
        return [];
    }
    if(len <= 2) {
        return nums[0];
    }
    let count = 1;
    let candidate = nums[0];
    for(let i = 1; i < len; i++) {
        if(count === 0) {
            candidate = nums[i];
        }
        count += (nums[i] === candidate) ? 1 : -1;
    }
    return candidate;
};
```

It might use O(1) space, but it is not fast.

### 189. rotate array | medium

```javascript
/**
 * @param {number[]} nums
 * @param {number} k
 * @return {void} Do not return anything, modify nums in-place instead.
 */
var rotate = function(nums, k) {
    const l = nums.length;
    if (l === 0 || k % l === 0) {
        return;
    }
    const r = k % l;
    const R = l - r;
    nums.unshift(...nums.splice(R))
}
```

### 345 reverse vowels of a string

2023.11.08 - easy

```rust
fn reverse_vowels(s: String) -> String {
    let mut vowels:Vec<char> = Vec::new();
    for c in s.chars() {
        match c {
            'a' | 'e' | 'i' | 'o' | 'u' | 'A' | 'E' | 'I' | 'O' | 'U' => vowels.push(c),
            _ => continue
        }
    }

    let mut ri = vowels.len() - 1;
    let mut t = String::new();

    for c in s.chars() {
        match c {
            'a' | 'e' | 'i' | 'o' | 'u' | 'A' | 'E' | 'I' | 'O' | 'U' => {
                t.push(vowels[ri]);
                ri -= 1;
            },
            _ => t.push(c)
        }
    }
    return t;
}
```

```javascript

/**
 * @param {string} s
 * @return {string}
 */
var reverseVowels = function(s) {
    if(!s || typeof s !== "string" || s.length < 2) {
        return s;
    }
    const vowels = ['a', 'e', 'i', 'o', 'u'];
    const len = s.length;
    const chars = s.split('');
    let l = 0, r = len - 1;
    while(l < r) {
        while(l < r && l < len &&
            !vowels.includes(chars[l].toLowerCase())) {
            l++;
        }
        while(r > l && r > 0 &&
            !vowels.includes(chars[r].toLowerCase())) {
            r--;
        }
        if(l < r) {
            const c = chars[l];
            chars[l] = chars[r];
            chars[r] = c;
            l++;
            r--;
        }
    }
    return chars.join('');
};

```

```cpp

class Solution {
public:
    string reverseVowels(string s) {
        int i = 0, j = s.size() - 1;
        while (i < j) {
            i = s.find_first_of("aeiouAEIOU", i);
            j = s.find_last_of("aeiouAEIOU", j);
            if (i < j) {
                swap(s[i++], s[j--]);
            }
        }
        return s;
    }
};

```

This gives me idea to write `firstIndexOf` and `lastIndexOf` functions.

```javascript
/**
 * 
 * @param inputStr {string}
 * @param toFindStr {string}
 * @param startFrom {number}
 * @returns {number}
 */
function findFirstIndexOf(inputStr, toFindStr, startFrom) {
    const len = inputStr.length;
    for(let i = startFrom; i < len; i++) {
        if(toFindStr.includes(inputStr[i])) {
            return i;
        }
    }
    return +Infinity;
}

/**
 *
 * @param inputStr {string}
 * @param toFindStr {string}
 * @param startFrom {number}
 * @returns {number}
 */
function findLastIndexOf(inputStr, toFindStr, startFrom) {
    for(let i = startFrom; i >= 0; i--) {
        if (toFindStr.includes(inputStr[i])) {
            return i;
        }
    }
    return -Infinity;
}

```

Solution with using the functions above:

```javascript
/**
 * @param {string} s
 * @return {string}
 */
var reverseVowels = function(s) {
    if(!s || typeof s !== "string" || s.length < 2) {
        return s;
    }
    const vowels = "aeiouAEIOU"
    const len = s.length;
    const chars = s.split('');
    let l = 0, r = len - 1;
    while(l < r) {
        l = findFirstIndexOf(s, vowels, l);
        r = findLastIndexOf(s, vowels, r);
        if(l < r) {
            const c = chars[l];
            chars[l] = chars[r];
            chars[r] = c;
            l++;
            r--;
        }
    }
    return chars.join('');
};
```

### 3. Longest Substring Without Repeating Characters

```javascript

function tokenizeOnDuplicates(str) {
    const out = [];
    const len = str.length;
    let current = "";
    for(let i = 0; i < len; i++) {
        const ch = str[i];
        if(current.includes(ch)) {
            out.push(current);
            current = current.slice(current.indexOf(ch) + 1);
        }
        current += ch;
    }
    out.push(current);
    return out;
}

function lengthOfLongestSubstring(str) {
    let tokens = tokenizeOnDuplicates(str);
    const sorted = tokens.sort((a, b) => b.length - a.length);
    return sorted[0].length;
}

```

### 4. Median of Two Sorted Arrays

```javascript
/**
 * @param {number[]} nums1
 * @param {number[]} nums2
 * @return {number}
 */
var findMedianSortedArrays = function(nums1, nums2) {
    const l1 = nums1.length;
    const l2 = nums2.length;
    const out = [];

    let i1 = 0, i2 = 0;
    while(i1 < l1 && i2 < l2) {
        if(nums1[i1] < nums2[i2]) {
            out.push(nums1[i1]);
            i1++;
        } else {
            out.push(nums2[i2]);
            i2++;
        }
    }
    while(i1 < l1) {
        out.push(nums1[i1]);
        i1++;
    }
    while(i2 < l2) {
        out.push(nums2[i2]);
        i2++;
    }
    const len = out.length;
    // console.log({out, len});
    if(len%2 === 0) {
        return Math.round(out[Math.floor(len/2)] + out[Math.floor(len/2) - 1])/2;
    } else {
        return out[Math.floor(len/2)];
    }
};

```

### 1304 Find N unique integers sum up to zero

```javascript

/**
 * @param {number} n
 * @return {number[]}
 */
var sumZero = function(n) {
    if(n === 0) {
        return [];
    }
    if(n === 1) {
        return [0];
    }
    if(n === 2) {
        return [-1, 1];
    }
    const half = Math.floor(n/2);
    const out = [];
    if(n % 2 === 0) {
        for(let i = -1 * half; i < 0; i++) {
            out.push(i);
        }
        for(let i = 1; i <= half; i++) {
            out.push(i);
        }
    } else {
        for(let i = -1 * half; i <= half; i++) {
            out.push(i);
        }
    }
    return out;
};


/**
 * @param {number} n
 * @return {number[]}
 */
var sumZero = function(n) {
    if(n === 0) {
        return [];
    }
    if(n === 1) {
        return [0];
    }
    if(n === 2) {
        return [-1, 1];
    }
    const half = Math.floor(n/2);
    const out = [];
    for(let i = 1; i <= half; i++) {
        out.push(i);
        out.push(-1 * i);
    }
    if(n % 2 === 1) {
        out.push(0);
    }
    return out;
};

/**
 * @param {number} n
 * @return {number[]}
 */
var sumZero = function(n) {
    const half = Math.floor(n/2);
    const out = [];
    for(let i = 1; i <= half; i++) {
        out.push(i);
        out.push(-1 * i);
    }
    if(n % 2 === 1) {
        out.push(0);
    }
    return out;
};

```

## 100s

### [100. Same Tree](https://leetcode.com/problems/same-tree/)

#techniques/dfs

```typescript
function isSameTree(p: TreeNode | null, q: TreeNode | null): boolean {
    if (!p && !q) { return true; }
    if ((p && !q) || (!p && q)) { return false; }
    return p && q && 
        p.val === q.val && 
        isSameTree(p.left, q.left) && 
        isSameTree(p.right, q.right);
}
```

```javascript
var isSameTree = function(p, q) {
    if(!p && !q) {
        return true;
    }
    if((p && !q) || (!p && q)) {
        return false;
    }
    return p.val === q.val && 
        (isSameTree(p.left, q.left)) &&
        (isSameTree(p.right, q.right));
};
```

```go
func isSameTree(p *TreeNode, q *TreeNode) bool {
    if p == nil && q == nil {
        return true
    }
    if p == nil && q != nil {
        return false
    }
    if p != nil && q == nil {
        return false
    }
    return isSameTree(p.Left, q.Left) && 
    isSameTree(p.Right, q.Right) &&
    p.Val == q.Val;
}
```

### [101. Symmetric Tree](https://leetcode.com/problems/symmetric-tree/)

From 100 above, it changes the logic a bit in node left,right match.

```typescript
function isSymmetric(root: TreeNode | null): boolean {
    function isSameTree(p: TreeNode | null, q: TreeNode | null): boolean {
        if (!p && !q) { return true; }
        if ((p && !q) || (!p && q)) { return false; }
        return p && q &&
            p.val === q.val &&
            isSameTree(p.left, q.right) &&
            isSameTree(p.right, q.left);
    }

    return isSameTree(root.left, root.right);
}
```

```javascript
var isSymmetric = function(root) {
    if(!root) {
        return true;
    }
    const l = buildLeft(root.left);
    const r = buildRight(root.right);
    let same = true;
    for(let i = 0; i < l.length && same; i++) {
        same = same && l[i] === r[i];
        if(!same) {
            return false;
        }
    }
    return true;
};

function buildLeft(r, out = []) {
    if(!r) {
        out.push(-101);
        return out;
    }
    out.push(r.val);
    buildLeft(r.left, out);
    buildLeft(r.right, out);
    return out;
}

function buildRight(r, out = []) {
    if(!r) {
        out.push(-101);
        return out;
    }
    out.push(r.val);
    buildRight(r.right, out);
    buildRight(r.left, out);
    return out;
}

var isSymmetric = function(root) {
    if(!root) {
        return true;
    }
    return check(root.left, root.right);
};

function check(p, q) {
    if(!p && !q) {
        return true;
    }
    if((!p && q) || (p && !q) || (p.val !== q.val)) {
        return false;
    }
    return check(p.left, q.right) && check(p.right, q.left);
}

var isSymmetric = function(root) {
    if(!root) {
        return true;
    }
    return check(root.left, root.right);
};

function check(p, q) {
    if(!p && !q) {
        return true;
    }
    if((!p && q) || (p && !q)) {
        return false;
    }
    return p.val === q.val && check(p.left, q.right) && check(p.right, q.left);
}
```

```go
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func isSymmetric(root *TreeNode) bool {
    if root == nil {
        return true
    }
    return check(root.Left, root.Right)
}

func check(p *TreeNode, q *TreeNode) bool {
    if p == nil && q == nil {
        return true
    }
    if (p == nil && q != nil) || (p != nil && q == nil) || (p.Val != q.Val) {
        return false
    }
    return check(p.Left, q.Right) && check(p.Right, q.Left)
}

```

### 103 binary tree zigzag level order traversal

```javascript
/**
 * Definition for a binary tree node.
 * function TreeNode(val, left, right) {
 *     this.val = (val===undefined ? 0 : val)
 *     this.left = (left===undefined ? null : left)
 *     this.right = (right===undefined ? null : right)
 * }
 */
/**
 * @param {TreeNode} root
 * @return {number[][]}
 */
var zigzagLevelOrder = function(root) {
    if(!root) {
        return [];
    }
    let max = 0;
    let current = -1;
    const levels = { 0: [root] };
    while(current < max) {
        current++;
        const nodes = levels[current];
        max = nodes.some(n => n !== null) ? max + 1 : max;
        const values = nodes.map(n => n.val);
        levels[current] = current % 2 === 0 ? values : values.reverse();
        if(current === max) {
            break;
        }
        const newNodes = [];
        nodes.forEach(n => {
            n.left && newNodes.push(n.left);
            n.right && newNodes.push(n.right);
        });
        levels[max] = newNodes;
    }
    return Object.values(levels).filter(i => i.length > 0);
};
```

### 104 maximum depth of binary tree

```javascript
/**
 * Definition for a binary tree node.
 * function TreeNode(val, left, right) {
 *     this.val = (val===undefined ? 0 : val)
 *     this.left = (left===undefined ? null : left)
 *     this.right = (right===undefined ? null : right)
 * }
 */
/**
 * 2023.08.30
 * @param {TreeNode} root
 * @return {number}
 */
var maxDepth = function(root) {
    let level = 0;
    let nodes = [root].filter(i => i);
    while(nodes.length > 0) {
        const newNodes = [];
        nodes.forEach(n => {
            newNodes.push(n.left);
            newNodes.push(n.right);
        });
        nodes = newNodes.filter(i => i);
        level++;
    }
    return level;
};


/**
 * Definition for a binary tree node.
 * function TreeNode(val, left, right) {
 *     this.val = (val===undefined ? 0 : val)
 *     this.left = (left===undefined ? null : left)
 *     this.right = (right===undefined ? null : right)
 * }
 */
/**
 * 2022.02.14
 * @param {TreeNode} root
 * @return {number}
 */
var maxDepth = function(root) {
    if(!root) {
        return 0
    }
    if(!root.left && !root.right) {
        return 1
    } else {
        return 1 + (Math.max(maxDepth(root.left), maxDepth(root.right)))
    }
};

```

### 105 Construct binary tree from preorder and inorder traversal

```javascript
/**
 * Definition for a binary tree node.
 * function TreeNode(val, left, right) {
 *     this.val = (val===undefined ? 0 : val)
 *     this.left = (left===undefined ? null : left)
 *     this.right = (right===undefined ? null : right)
 * }
 */
/**
 * 2023.08.30
 * @param {number[]} preorder
 * @param {number[]} inorder
 * @return {TreeNode}
 */
var buildTree = function(preorder, inorder) {
    if(preorder.length === 0) {
        return null;
    }
    if(preorder.length === 1) {
        return new TreeNode(preorder[0]);
    }
    const val = preorder.shift();
    const root = new TreeNode(val);

    const pivot = inorder.indexOf(val);
    const leftInorder = inorder.slice(0, pivot);
    const rightInorder = inorder.slice(pivot + 1);
    const leftPreorder = preorder.slice(0, leftInorder.length);
    const rightPreorder = preorder.slice(leftInorder.length);
    console.log({inorder, preorder, pivot, leftInorder, rightInorder, leftPreorder, rightPreorder})
    root.left = buildTree(leftPreorder, leftInorder);
    root.right = buildTree(rightPreorder, rightInorder);
    return root;
};
```

### 106 Construct binary tree from inorder and postorder traversal

Similar logic to 105

```javascript
/**
 * @param {number[]} inorder
 * @param {number[]} postorder
 * @return {TreeNode}
 */
var buildTree = function(inorder, postorder) {
    if(inorder.length === 0) {
        return null;
    }
    const val = postorder.pop();
    const root = new TreeNode(val);
    if(inorder.length === 1) {
        return root;
    }
    const pivot = inorder.indexOf(val);
    const leftInorder = inorder.slice(0, pivot);
    const rightInorder = inorder.slice(pivot+1);
    const leftPostorder = postorder.slice(0, leftInorder.length);
    const rightPostorder = postorder.slice(leftInorder.length);
    root.left = buildTree(leftInorder, leftPostorder);
    root.right = buildTree(rightInorder, rightPostorder);
    return root;
};

```

### 107 Binary tree level order traversal 2 - bottom up

This is basically that level order traversal with a reverse at the end.

```javascript
/**
 * 2023.08.30
 * @param {TreeNode} r the root of the tree
 * @return {number[][]}
 */
var levelOrderBottom = function(r) {
    if(!r) {
        return [];
    }
    return lot(r).reverse();
};

function lot(r) {
    const levels = { 0: [r] }
    let current = -1;
    let max = 0;
    while(current < max) {
        current++;
        const nodes = levels[current];
        max = nodes.some(n => n !== null) ? max + 1 : max;
        levels[current] = nodes.map(n => n.val);
        if(max === current) {
            break;
        }
        const newNodes = [];
        nodes.forEach(n => {
            newNodes.push(n.left);
            newNodes.push(n.right);
        });
        levels[max] = newNodes.filter(i => i);
    }
    return Object.values(levels).filter(i => i.length > 0);
}
```

### 108 Convert sorted array to binary search tree

```javascript

/**
 * 2023.08.30
 * @param {number[]} nums
 * @return {TreeNode}
 */
var sortedArrayToBST = function(nums) {
    if(nums.length === 1) {
        return new TreeNode(nums[0]);
    }
    if(nums.length === 2) {
        const root = new TreeNode(nums[0]);
        root.right = new TreeNode(nums[1]);
        return root;
    }
    const mid = Math.floor(nums.length/2);
    const root = new TreeNode(nums[mid]);
    root.left = sortedArrayToBST(nums.slice(0, mid));
    root.right = sortedArrayToBST(nums.slice(mid + 1));
    return root;
};

```

### 111 Minimum depth of binary tree

```javascript

/**
 * 2023.08.30
 * @param {TreeNode} root
 * @return {number}
 */
var minDepth = function(root) {
    if(!root) {
        return 0;
    }
    const out = [];
    calculate(root, 1, out);
    return Math.min.apply(null, out);
};

function calculate(root, d = 1, out = []) {
    if(!root) {
        return;
    }
    if(root && !root.left && !root.right) {
        out.push(d);
    }
    calculate(root.left, d+1, out);
    calculate(root.right, d+1, out);
}

/**
 * 2022.02.14
 * @param {TreeNode} root
 * @return {number}
 */
var minDepth = function(root, min = 1, mins = []) {
    if(!root) {
        return 0
    }
    if(!root.left && !root.right) {
        mins.push(min)
    } else {
        minDepth(root.left, min + 1, mins)
        minDepth(root.right, min + 1, mins)
    }
    return Math.min.apply(null, mins)
};

```

### 112 Path sum

```javascript
/**
 * 2023.08.30
 * @param {TreeNode} root
 * @param {number} targetSum
 * @return {boolean}
 */
var hasPathSum = function(root, targetSum) {
    return calculate(root, targetSum, 0);
};

function calculate(node, target, running) {
    if(!node) {
        return false;
    }
    if(node && !node.left && !node.right) {
        return running + node.val === target;
    }
    return calculate(node.left, target, running + node.val) || calculate(node.right, target, running + node.val);
}
```

### 113 Path sum 2

```javascript
/**
 * Definition for a binary tree node.
 * function TreeNode(val, left, right) {
 *     this.val = (val===undefined ? 0 : val)
 *     this.left = (left===undefined ? null : left)
 *     this.right = (right===undefined ? null : right)
 * }
 */
/**
 * 2023.08.30
 * @param {TreeNode} root
 * @param {number} targetSum
 * @return {number[][]}
 */
var pathSum = function(root, targetSum) {
    if(!root) {
        return [];
    }
    const path = [];
    calculate(root, targetSum, [], path)
    return path;
};

/**
 * @param {TreeNode} n the node
 * @param {number} t the targetSum
 * @param {number[]} r the running sum container
 * @param {number[][]} p the path container
 */
function calculate(n, t, r, p) {
    if(!n) {
        return;
    }
    if(n && !n.left && !n.right) {
        const sum = n.val + r.reduce((a, c) => a + c, 0);
        if(sum === t) {
            p.push([...r, n.val]);
        }
        return;
    }
    calculate(n.left, t, [...r, n.val], p);
    calculate(n.right, t, [...r, n.val], p);
}
```

### 118 Pascal's triangle

2023.10.17 easy

```javascript
/**
 * @param {number} numRows
 * @return {number[][]}
 */
var generate = function(r) {
    const out = Array.from({length: r}, _ => [1]);
    for(let i = 1; i < r; i++) {
        for(let j = 1; j <= i; j++) {
            out[i][j] = out[i-1][j-1] + (out[i-1][j] || 0);
        }
    }
    return out;
};
```

### 119 Pascal's triangle II

2023.10.17 easy

```javascript
/**
 * @param {number} rowIndex
 * @return {number[]}
 */
var getRow = function(rowIndex) {
    const out = Array.from({length: rowIndex + 1}, _ => [1]);
    for(let i = 1; i <= rowIndex; i++) {
        for(let j = 1; j<=i; j++) {
            out[i][j] = out[i-1][j-1] + (out[i-1][j] || 0);
        }
    }
    return out[rowIndex];
};
```

### 121 Best Time to Buy and Sell Stock

2023.06.09

```javascript
function maxProfit(prices) {
    const l = prices.length;
    let max = 0;
    for(let b = 0, s = 1; s < l; s++) {
        if(prices[b] < prices[s]) {
            max = Math.max(max, prices[s] - prices[b]);
        } else {
            b = s;
        }
    }
    return max;
}
```

2022.02.14

```javascript
/**
 * @param {number[]} prices
 * @return {number}
 */
function maxProfit(prices) {
    if (prices.length <= 1) {
        return 0;
    }
    let profit = 0;
    let buy = prices[0];
    for (let i = 1; i < prices.length; i++) {
        let sell = prices[i];
        if (sell < buy) {
            buy = sell;
            continue;
        }
        profit = Math.max(profit, sell - buy);
    }
    return profit;
}
```

### 122 Best Time to Buy and Sell Stock II

2023.10.10

```javascript
/**
 * You are given an integer array prices where prices[i] 
 * is the price of a given stock on the ith day.
 *
 * On each day, you may decide to buy and/or sell the stock.
 * You can only hold at most one share of the stock at any time. 
 * However, you can buy it then immediately sell it on the same day.
 *
 * Find and return the maximum profit you can achieve.
 * @param {number[]} prices
 * @return {number}
 */
var maxProfit = function(prices) {
    let picked = prices[0];
    let profit = 0;
    for(let i = 1; i < prices.length; i+=1) {
        if(prices[i] > picked) {
            profit += prices[i] - picked;
            picked = prices[i];
        } else {
            picked = prices[i];
        }
    }
    return profit;
};
```

### 136. Single Number

2023.10.25 - easy

Given a non-empty array of integers nums, every element appears twice except for one. Find that single one.

```javascript
/**
 * @param {number[]} nums
 * @return {number}
 */
var singleNumber = function(nums) {
    return nums.slice(1).reduce((a, c) => a ^ c, nums[0]);
};
```

### 137. Single Number II

2023.10.25 - medium

Given an integer array nums where every element appears three times except for one, which appears exactly once. Find the single element and return it.

```javascript
function singleNumber(nums) {
    let once = 0;
    let twice = 0;
    nums.forEach(n => {
        once = (once ^ n) & ~twice;
        twice = (twice ^ n) & ~once;
    });
    return once;
}
```

### 141 Linked List Cycle

```javascript
/**
 * Definition for singly-linked list.
 * function ListNode(val) {
 *     this.val = val;
 *     this.next = null;
 * }
 */

/**
 * @param {ListNode} head
 * @return {boolean}
 */
var hasCycle = function(head) {
    if(!head || !head.next) {
        return false;
    }
    let slow = head.next;
    let fast = head.next.next;
    while(fast && fast.next && slow !== fast) {
        slow = slow.next;
        fast = fast.next;
        if(fast == slow){
            return true;
        }
        if(fast.next) {
            fast = fast.next;
        }
    }
    return slow === fast;
};
```

### 157 Read N Characters Given Read4

2023.11.02 - easy - premium - garbage question description

```javascript
/**
 * Definition for read4()
 * 
 * @param {character[]} buf4 Destination buffer
 * @return {number} The number of actual characters read
 * read4 = function(buf4) {
 *     ...
 * };
 */

/**
 * @param {function} read4()
 * @return {function}
 */
var solution = function(read4) {
    
    /**
     * @param {character[]} buf Destination buffer
     * @param {number} n Number of characters to read
     * @return {number} The number of actual characters read
     */
    return function(buf, n) {
        let out = "";
        let count = 0;
        let read = 0;

        while(read < n) {
            const r =  read4(buf);
            if (r === 0) {
                break;
            }
            out += buf.join('').slice(0, (n - read));
            read += r;
            if(r < 4) {
                break;
            }
            buf.length = 0;
        }
        console.log({buf, out,count, read});
        buf.length = 0;
        buf.push(out);
        return read;
    };
};
```

Second attempt:

```javascript
function solution(read4) {
    return function(outputBuffer, MAX_COUNT) {
        let total = 0;
        while(total < MAX_COUNT) {
            let tempBuffer = [];
            const count = read4(tempBuffer);
            if(count === 0) {
                break;
            }
            let i = 0;
            while(i < count && total < MAX_COUNT) {
                outputBuffer[total++] = tempBuffer[i++];
            }
            if(count < 4) {
                break;
            }
        }
        return total;
    }
}
```

### [191. Number of 1 Bits](https://leetcode.com/problems/number-of-1-bits/)

[Hamming Weight in PG](programming/programming-glossary.md#Hamming%20Weight)

```typescript
// 2026.02.21 | 100%/87%
function hammingWeight(n: number): number {
    let count = 0;
    while (n) {
        count++;
        n &= (n - 1);
    }
    return count;
};
```

## 200s

### 217 contains duplicate

```javascript

// 2023.06.09
function containsDuplicate(nums) {
    return Object.values(nums.reduce((a, c) => {
        a[c] = (a[c] || 0) + 1;
        return a;
    }, {})).some(i => i > 1);
}

/**
 * 2023.06.08
 * @param {number[]} nums
 * @return {boolean}
 */
var containsDuplicate = function(nums) {
    return (new Set(nums)).size !== nums.length;
};

/**
 * 2023.06.08
 * @param {number[]} nums
 * @return {boolean}
 */
var containsDuplicate = function(nums) {
    const hash = {};
    nums.forEach(n => {
        hash[n] = (hash[n] || 0) + 1;
    });
    return Object.values(hash).some(i => i > 1)
};

/**
 * 2022.02.14
 * @param {number[]} nums
 * @return {boolean}
 */
var containsDuplicate = function(nums) {
    return Array.from(new Set(nums)).length !== nums.length
};

```

### [231. Power of Two](https://leetcode.com/problems/power-of-two/)

```typescript
// 2026.02.21
function isPowerOfTwo(n: number): boolean {
    if (n <= 0) { return false; }
    return (n & (n - 1)) === 0;
}
```

## 300s

### [326. Power of Three](https://leetcode.com/problems/power-of-three/)

```typescript
function isPowerOfThree(n: number): boolean {
    if (n <= 0) {
        return false;
    }
    while (n > 1) {
        n /= 3;
    }
    return n === 1;
};
```

### [338. Counting Bits](https://leetcode.com/problems/counting-bits/)

```typescript
// 2026.02.21 | easy
function countBits(n: number): number[] {
    return Array(n + 1).fill(0).map((_, i) => hammingWeight(i));
};

// 191 hammingWeight(n)
```

### [342. Power of Four](https://leetcode.com/problems/power-of-four/)

```typescript
function isPowerOfFour(n: number): boolean {
    if (n <= 0) {
        return false;
    }
    while (n > 1) {
        n /= 4;
    }
    return n === 1;
};
```

## 400s

### [496. Next Greater Element I](https://leetcode.com/problems/next-greater-element-i/) | easy

#algorithms/monotonic-stack

```typescript
// 2026.02.19 | beats 90% cpu
function nextGreaterElement(nums1: number[], nums2: number[]): number[] {
    const out = [];
    for (let h = 0; h < nums1.length; h++) {
        const index = nums2.indexOf(nums1[h]);
        let found = false;
        for (let i = index + 1; i < nums2.length && !found; i++) {
            if (nums2[i] > nums1[h]) {
                // console.log({ b: nums2[i], a: nums1[h] })
                found = true;
                out.push(nums2[i]);
            }
        }
        if (!found) {
            out.push(-1);
        }
    }
    return out;
};
```

```typescript
// 2026.02.19 | beats 80% cpu; 89% mem 
function nextGreaterElement(nums1: number[], nums2: number[]): number[] {
    const stack = [];
    const greater = [];
    for (let i = nums2.length - 1; i >= 0; i--) {
        const curr = nums2[i];
        while (stack.length > 0 && curr >= stack[stack.length - 1]) {
            stack.pop();
        }

        if (stack.length === 0) {
            greater[i] = -1;
        } else {
            greater[i] = stack[stack.length - 1];
        }

        stack.push(curr);
    }

    return nums1.map(v => greater[nums2.indexOf(v)]);
};
```

## 500s

### [501. Find Mode in Binary Search Tree](https://leetcode.com/problems/find-mode-in-binary-search-tree/)

```typescript
// brute force, non-tree
function findMode(root: TreeNode | null): number[] {
    const freq = new Map<number, number>();
    function inorder(node) {
        if (!node) { return; }
        inorder(node.left);
        freq.set(node.val, freq.has(node.val) ? freq.get(node.val) + 1 : 1);
        inorder(node.right);
    }
    inorder(root);
    const max = Math.max(...freq.values());
    const out = [];
    for (const [k, v] of freq.entries()) {
        if (v === max) {
            out.push(k);
        }
    }
    return out;
};

// using BST inorder relationship
function findMode(root: TreeNode | null): number[] {
    let prev = null, count = 0, max = 0, modes = [];
    function inorder(node) {
        if (!node) { return; }
        inorder(node.left);
        if (prev === node.val) {
            count++;
        } else {
            count = 1;
        }
        if (count > max) {
            max = count;
            modes = [node.val];
        } else if (count === max) {
            modes.push(node.val);
        }
        prev = node.val;
        inorder(node.right);
    }
    inorder(root);
    return modes;
};
```

## 600s

### [678. Valid Parenthesis String](https://leetcode.com/problems/valid-parenthesis-string/)

```typescript
// 2026.02.20 
function checkValidString(str: string): boolean {
    let minOpen = 0, maxOpen = 0;
    for (let i = 0; i < str.length; i++) {
        switch (str[i]) {
            case "(": minOpen++; maxOpen++; break;
            case ")": minOpen--; maxOpen--; break;
            case "*": minOpen--; maxOpen++; break;
        }
        minOpen = Math.max(0, minOpen);
        if (maxOpen < 0) {
            return false;
        }
    }

    return minOpen === 0;
};

```


### [693. Binary Number with Alternating Bits](https://leetcode.com/problems/binary-number-with-alternating-bits/)

```typescript
// 1
function hasAlternatingBits(n: number): boolean {
    let bin = n.toString(2).split("").map(n => parseInt(n));
    for (let i = 1; i < bin.length; i++) {
        if ((bin[i] ^ bin[i - 1]) === 0) {
            return false;
        }
    }
    return true;
}

// 2
function hasAlternatingBits(n: number): boolean {
    let bin = n.toString(2);
    for (let i = 1; i < bin.length; i++) {
        if (bin[i] === bin[i - 1]) {
            return false;
        }
    }
    return true;
}

// 3
function hasAlternatingBits(n: number): boolean {
    return !n.toString(2).split("0").some(x => x.length > 1) && !n.toString(2).split("1").some(x => x.length > 1);
}
```
### [696. Count Binary Substrings](https://leetcode.com/problems/count-binary-substrings/)

#substring #encoding/runlength

```typescript
// #error/TLE 
function countBinarySubstrings(s: string): number {
    let count = 0;
    let half = Math.floor(s.length / 2);
    for (let i = 1; i <= half; i++) {
        const stra = Array(i).fill("0").join("") + Array(i).fill("1").join("");
        count += [...s.matchAll(new RegExp(`${stra}`, "g"))].length;
        const strb = Array(i).fill("1").join("") + Array(i).fill("0").join("");
        count += [...s.matchAll(new RegExp(`${strb}`, "g"))].length;
        // console.log({ stra, strb, count });
    }
    return count;
}
```

```typescript
// slowest | #revision 
function countBinarySubstrings(s: string): number {
    let count = 0;
    const values = rle(s);
    for (let i = 1; i < values.length; i++) {
        const [c1, v1] = values[i-1];
        const [c2, v2] = values[i];
        count += Math.min(c1, c2);
    }
    return count;
};

function rle(s: string) {
    let out = [];
    let count = 1;
    for (let i = 1; i < s.length; i++) {
        if (s[i - 1] === s[i]) {
            count++;
        } else {
            out.push([count, s[i - 1]]);
            count = 1;
        }
    }
    out.push([count, s[s.length - 1]]);
    return out;
}
```

```typescript
function countBinarySubstrings(s: string): number {
    let total = 0;
    const lens = runlength_encoding(s);
    // console.log({ lens });
    for (let i = 1; i < lens.length; i++) {
        total += Math.min(lens[i - 1].len, lens[i].len);
    }
    return total;
};

function runlength_encoding(str: string): { len: number, char: string }[] {
    const out = [];
    let len = 1;
    let char = str[0];
    for (let i = 1; i < str.length; i++) {
        if (str[i] === char) {
            len++;
        } else {
            out.push({ len, char });
            len = 1;
            char = str[i];
        }
    }
    out.push({ len, char });
    return out;
}
```

Note that in the code below, array out of bound which is undefined in javacsript is hacked to generate the correct result.
Otherwise use the commented out line after the loop exits and bound the loop check to less than s.length.

```typescript
function countBinarySubstrings(s: string): number {
    let curr = 1;
    let prev = 0;
    let total = 0;
    for (let i = 1; i <= s.length; i++) { // <- note the = sign
        if (s[i] === s[i - 1]) {
            curr++;
        } else {
            total += Math.min(curr, prev);
            prev = curr;
            curr = 1;
        }
    }
    // total += Math.min(curr, prev); 
    return total;
}
```

## 700s

### [761. Special Binary String](https://leetcode.com/problems/special-binary-string/)

Dyck word. #programming/cfg #leetcode/hard

```typescript
// fn(s) => 1 + sort(fn(s.slice(1, -1))) + 0
function makeLargestSpecial(s: string): string {
    let balance = 0;
    let substrs = [];
    let lastIndex = 0;
    for (let i = 0; i < s.length; i++) {
        balance += (s[i] === "0") ? -1 : 1;
        if (balance === 0) { // found 1*0
            const toCheck = s.substring(lastIndex + 1, i); // *
            const str = "1" + makeLargestSpecial(toCheck) + "0"; // 1_sorted-string_0
            substrs.push(str);
            lastIndex = i + 1;
        }
    }
    return substrs.sort((a, b) => b.localeCompare(a)).join("");
}

```

### [762. Prime Number of Set Bits in Binary Representation](https://leetcode.com/problems/prime-number-of-set-bits-in-binary-representation/)

```typescript
// 2026.02.21 | 50%/50%
function countPrimeSetBits(left: number, right: number): number {
    const primes = [2, 3, 5, 7, 11, 13, 17, 19];
    let count = 0;
    for (let i = left; i <= right; i++) {
        let bin = i;
        let set = 0;
        while (bin) {
            set += (bin & 1) ? 1 : 0;
            bin >>= 1;
        }
        if (primes.includes(set)) {
            count++;
        }
    }
    return count;
};
```

With just following small change, the efficiency jumps to 66%(cpu)/100%(mem):

```typescript
            set++;
            bin &= (bin - 1);
```

The logic is that `x & (x-1)` turns off right most set bit.

## 771. Jewels and Stones | easy

2023.11.08

```rust

fn num_jewels_in_stones(jewels: String, stones: String) -> i32 {
    stones.chars().filter(|&s| jewels.contains(s)).count() as i32
}

impl Solution {
    pub fn num_jewels_in_stones(jewels: String, stones: String) -> i32 {
        let mut count: i32 = 0;
        for jewel in jewels.chars() {
            count += stones.chars().filter(|&x| x == jewel).count() as i32;
        }
        return count;
    }
}

```

2023.09.17

```rust
impl Solution {
    pub fn num_jewels_in_stones(jewels: String, stones: String) -> i32 {
        let mut count: i32 = 0;
        for jewel in jewels.chars() {
            for stone in stones.chars() {
                if jewel == stone {
                    count += 1;
                }
            }
        }
        return count;
    }
}

```

## 800s

### [868. Binary Gap](https://leetcode.com/problems/binary-gap/)

```typescript
// 2026.02.26
function binaryGap(n: number): number {
    const bin = n.toString(2);
    let prev = null;
    let max = 0;
    for (let i = 0; i < bin.length; i++) {
        if (bin[i] === "1") {
            if (prev === null) {
                prev = i;
                continue;
            }
            max = Math.max(max, i - prev);
            prev = i;
        }
    }
    return max;
}
```

```typescript
// 2026.02.22
function binaryGap(n: number): number {
    let max = 0;
    const bin = n.toString(2);
    let prev = bin.indexOf("1");
    let curr = bin.indexOf("1", prev + 1);
    while (prev !== -1 && curr !== -1) {
        max = Math.max(max, curr - prev);
        prev = curr;
        curr = bin.indexOf("1", prev + 1);
    }
    return max;
}

```

### 876 Middle of the Linked List

2023.10.10

```javascript
/** caveat: return second middle node if there are two middle nodes (even number of elements)
 * check for `fast.next`
 */
/**
 * Definition for singly-linked list.
 * function ListNode(val, next) {
 *     this.val = (val===undefined ? 0 : val)
 *     this.next = (next===undefined ? null : next)
 * }
 */
/**
 * @param {ListNode} head
 * @return {ListNode}
 */
var middleNode = function(head) {
    let slow = head;
    let fast = head;
    while(fast.next) {
        slow = slow.next;
        fast = fast.next;
        if(fast.next) {
            fast = fast.next;
        }
    }
    return slow;
};
```

If you want first node, when there are two middle numbers:

```javascript
var middleNode = function(head) {
    let slow = head;
    let fast = head;
    while(fast.next && fast.next.next) {
        slow = slow.next;
        fast = fast.next;
        if(fast.next) {
            fast = fast.next;
        }
    }
    return slow;
};
```

## Ransom Note

```javascript
/**
 * Given two strings ransomNote and magazine, 
 * return true if ransomNote can be constructed 
 * by using the letters from magazine and false otherwise.
 *
 * Each letter in magazine can only be used once in ransomNote.
 * @param ransomNote
 * @param magazine
 * @returns {boolean}
 */
var canConstruct = function(ransomNote, magazine) {
    ransomNote = ransomNote.split('').sort();
    magazine = magazine.split('').sort();
    for(let i = 0; i < ransomNote.length; i++) {
        const letter = ransomNote[i];
        const index = magazine.indexOf(letter);
        if(index === -1) {
            return false;
        }
        magazine.splice(index, 1);
    }
    return true;
};
```

## 1000s

### [1017. Convert to Base -2](https://leetcode.com/problems/convert-to-base-2/)

```typescript
function baseNeg2(n: number): string {
    if (n === 0) return "0";

    let result = [];

    while (n !== 0) {
        let remainder = n & 1;
        result.push(remainder);
        n = (n - remainder) / -2;
    }

    return result.reverse().join("");
}
```

### [1022. Sum of Root To Leaf Binary Numbers](https://leetcode.com/problems/sum-of-root-to-leaf-binary-numbers/)

Intuition: Build binary strings as we traverse down; when reached the leaf, parse to integer and add the number to total.

```typescript
function sumRootToLeaf(root: TreeNode | null): number {
    function descend(node, current = "") : number {
        if (!node) {
            return 0;
        }
        if (node.left === null && node.right === null) {
            return parseInt(current + node.val, 2);
        }
        return descend(node.left, current + node.val) + descend(node.right, current + node.val);
    }
    return descend(root, "");
}
```

## 1100s

1. Defanging an IP Address

2023.11.08 | easy

```rust

impl Solution {
    pub fn defang_i_paddr(address: String) -> String {
        let mut defangled = String::new();
        for c in address.chars() {
            match c {
                '.' => defangled.push_str("[.]"),
                _ => defangled.push(c)
            }
        }
        defangled
    }
}

fn defang_i_paddr(address: String) -> String {
    address.replace(".", "[.]")
}

```

### 1119. Remove Vowels from a String | easy

2023.11.08

```rust
fn remove_vowels(s: String) -> String {
    let mut t = String::new();
    for ch in s.chars() {
        match ch {
            'a' | 'e' | 'i' | 'o' | 'u' => continue,
            _ => t.push(ch)
        }
    }
    t
}
```

### 1165. Single-Row Keyboard | easy

2023.11.08

```rust
impl Solution {
    pub fn calculate_time(keyboard: String, word: String) -> i32 {
        let mut time = 0;
        let mut prev = 0;
        for (i, c) in word.chars().enumerate() {
            let curr = keyboard.chars().position(|x| x == c).unwrap();
            time +=  ((curr - prev) as i32).abs();
            prev = curr;
        }
        time
    }
}
```

## 1300s

### 1313. Decompress Run-Length Encoded List

https://leetcode.com/problems/decompress-run-length-encoded-list/description

#encoding/runlength

```typescript
function decompressRLElist(nums: number[]): number[] {
    const out = [];
    for (let i = 0; i < nums.length; i += 2) {
        const freq = nums[i];
        const num = nums[i + 1];
        out.push(Array(freq).fill(num));
    }
    return out.reduce((a, c) => a.concat(c), []);
};
```

```typescript
// beats 80% cpu; 50% mem
function decompressRLElist(nums: number[]): number[] {
    const out = [];
    for (let i = 0; i < nums.length; i += 2) {
        const freq = nums[i];
        const num = nums[i + 1];
        out.push(...Array(freq).fill(num));
    }
    return out;
};
```

### [1356. Sort Integers by The Number of 1 Bits](https://leetcode.com/problems/sort-integers-by-the-number-of-1-bits/)

[bit-count](programming/bit-count.md)

1. Sort a b => a - b is "ASC"
2. #techniques/bits countOnes
```typescript
function sortByBits(arr: number[]): number[] {
    return arr.map(v => ({ v, c: countOnes(v) }))
        .sort((a, b) => a.c === b.c ? a.v - b.v : a.c - b.c)
        .map(v => v.v);
};

function countOnes(num: number) {
    let count = 0;
    while (num) {
        num = num & (num - 1);
        count++;
    }
    return count;
}
```



```java
class Solution {
    public int[] sortByBits(int[] arr) {
        int[][] mapped = intToIntInt(arr, this::countOnes);
        // int[][] mapped = intToIntInt(arr, this::square);

        // System.out.println(Arrays.deepToString(mapped));

        Arrays.sort(mapped, (a, b) -> (a[1] == b[1]) ? Integer.compare(a[0], b[0]) : Integer.compare(a[1], b[1]));

        return Arrays.stream(mapped)
                .mapToInt(v -> v[0])
                .toArray();
    }

    public int countOnes(int num) {
        int count = 0;
        while (num != 0) {
            num = num & (num - 1);
            count++;
        }
        return count;
    }

    public int square(int num) {
        return num * num;
    }

    public int[][] intToIntInt(int[] arr, IntUnaryOperator op) {
        return Arrays.stream(arr)
                .mapToObj(num -> new int[] { num, op.applyAsInt(num) })
                .toArray(int[][]::new);

    }
}
```
## 1400s

### [1404. Number of Steps to Reduce a Number in Binary Representation to One](https://leetcode.com/problems/number-of-steps-to-reduce-a-number-in-binary-representation-to-one/)

Using bigint:
1. You can append `0b`, `0x` etc in front of a string to convert it to a BigInt. There is no `parseBigInt`.
2. Both operands must be of the same type i.e. BigInt and number do not work as mixed operands.
```typescript
function numSteps(s: string): number {
    let num = BigInt("0b" + s);
    let count = 0;
    while (num > 1) {
        count++;
        if (num % 2n === 0n) {
            num >>= 1n;
        } else {
            num++;
        }
    }
    return count;
}
```

```typescript
function numSteps(s: string): number {
    let count = 0;
    let carry = 0;
    for (let i = s.length - 1; i > 0; i--) {
        const bit = Number(s[i]);
        if (bit + carry === 1) {
            count += 2;
            carry = 1;
        } else {
            count++;
        }
    }
    return count + carry;
};
```

related: 2139
### [1461. Check If a String Contains All Binary Codes of Size K](https://leetcode.com/problems/check-if-a-string-contains-all-binary-codes-of-size-k/)

Key insights:

1. `k` only k length substrings are required to be checked as smaller substrings would be present in them.
2. put every substring in a set, set allows for unique on insertion, that guarantees that we have seen `2^k`  substrings

```typescript
function hasAllCodes(s: string, k: number): boolean {
    const max = 1 << k;
    const seen = new Set<string>();
    for (let i = 0; i < s.length - k + 1; i++) {
        seen.add(s.substring(i, i+k));
    }
    return seen.size >= max;
};
```

### [1480. Running Sum of 1d Array](https://leetcode.com/problems/running-sum-of-1d-array/)

```typescript
// beats 100% cpu
function runningSum(nums: number[]): number[] {
    const out = [nums[0]];
    for (let i = 1; i < nums.length; i++) {
        out.push(out[i - 1] + nums[i]);
    }
    return out;
};
```

```typescript
// beats 0% cpu, 5% mem
function runningSum(nums: number[]): number[] {
    return nums.slice(1).reduce((a, c) => [...a, a[a.length - 1] + c], [nums[0]]);
};
```

## 1500s

### [1545. Find Kth Bit in Nth Binary String](https://leetcode.com/problems/find-kth-bit-in-nth-binary-string/)

```typescript
function findKthBit(num: number, kay: number): string {
    return fn(num)[kay-1];
};

var fn = n => {
    let strs = ["0"];
    for (let i = 0; i < n; i++) {
        strs[i + 1] = strs[i] + "1" + strs[i].split("").map(x => x === "0" ? "1" : "0").reverse().join("");
    }
    return strs[n-1];
}

```


## 1600s

### 1678. Goal Parser Interpretation

2023.11.08

```rust
impl Solution {
    pub fn interpret(command: String) -> String {
        command.replace("(al)", "al").replace("()", "o")
    }
}
```

## 1700s

### [1758. Minimum Changes To Make Alternating Binary String](https://leetcode.com/problems/minimum-changes-to-make-alternating-binary-string/)

```typescript
function minOperations(s: string): number {
    const l = s.length;
    const ones = Array((l >> 1) + (l & 1)).fill("10").join("");
    const zeroes = Array((l >> 1) + (l & 1)).fill("01").join("");
    let distance1 = 0, distance0 = 0;
    for (let i = 0; i < l; i++) {
        if (s[i] !== zeroes[i]) {
            distance0++;
        }
        if (s[i] !== ones[i]) {
            distance1++;
        }
    }
    return Math.min(distance0, distance1);
}
```

### [1784. Check if Binary String Has at Most One Segment of Ones](https://leetcode.com/problems/check-if-binary-string-has-at-most-one-segment-of-ones/)

```typescript
// 2026.03.06 | 3
const checkOnesSegment = s => !s.includes("01");

// 2
function checkOnesSegment(s: string): boolean {
    let rightMostOne = s.lastIndexOf("1");
    let leftMostZero = s.indexOf("0");
    if(leftMostZero === -1) {
        return true;
    }
    return rightMostOne < leftMostZero;
}

// 1
function checkOnesSegment(s: string): boolean {
    if (!s || s.length === 0) { return false; }
    const l = s.length;
    if (s[0] === "0") { return false; } // because starts with "1"
    let rightMostOne = -1;
    let leftMostZero = Infinity;
    for (let i = l - 1; i >= 0; i--) {
        if (s[i] === "1" && rightMostOne === -1) {
            rightMostOne = i;
        }
        if (s[i] === "0") {
            leftMostZero = i;
        }
    }
    if (rightMostOne === -1) { return false; }
    return rightMostOne < leftMostZero;
}
```

## 1800s

### 1836. Remove Duplicates From an Unsorted Linked List

2023.10.25 - medium

```javascript

var deleteDuplicatesUnsorted = function(head) {
    if(!head || !head.next) {
        return head;
    }
    let tmp = head;
    const seen = new Set();
    const duplicates = new Set();
    while(tmp) {
        seen.add(tmp.val);
        let nxt = tmp.next;
        if(nxt && seen.has(nxt.val)) {
            duplicates.add(nxt.val);
        }
        tmp = nxt;
    }

    if(duplicates.length === 0) {
        return head;
    }

    tmp = head;
    while(tmp && duplicates.has(tmp.val)) {
        tmp = tmp.next;
    }
    if(!tmp) {
        return null;
    }
    head = tmp;

    tmp = head;
    while(tmp) {
        let nxt = tmp.next;
        while(nxt && duplicates.has(nxt.val)) {
            nxt = nxt.next;
        }
        tmp.next = nxt;
        tmp = nxt;
    }


    return head;
};

```

## 2000s

### 2011. Final Value of Variable After Performing Operations

2023.11.08 | easy

```rust
fn final_value_after_operations(operations: Vec<String>) -> i32 {
    let mut value = 0;
    for s in operations.iter() {
        match s.contains("++") {
            true => value += 1,
            false => value -= 1
        }
    }
    value
}

fn final_value_after_operations(operations: Vec<String>) -> i32 {
    operations.iter().map(|s| if s.contains("++") { 1 } else { -1 }).sum::<i32>()
}

fn final_value_after_operations(operations: Vec<String>) -> i32 {
    operations.iter().fold(0, |a, c| if c.contains("++") { a+1 } else { a-1 })
}
```

## 2095 Delete the Middle Node of a Linked List

```javascript

var deleteMiddle = function(head) {
    if(!head || !head.next) {
        return null;
    }
    if(!head.next.next) {
        head.next = null;
        return head;
    }

    let slow = head;
    let fast = head;
    let prev = null;
    while(fast && fast.next) {
        prev = slow;
        slow = slow.next;
        fast = fast.next;
        if(fast.next) {
            fast = fast.next;
        }
    }
    if(prev && prev.next && prev.next.next) {
        prev.next = prev.next.next;
    } else if(prev && prev.next) {
        prev.next = null;
    } else if(head && !head.next) {
        return null;
    }

    return head;
};

```

## 2100s

### 2114. Maximum Number of Words Found in Sentences

2023.11.08

```rust
fn most_words_found(sentences: Vec<String>) -> i32 {
    sentences.iter().map(|s| s.split_whitespace().count() as i32).max().unwrap()
}
```


### [2139. Minimum Moves to Reach Target Score](https://leetcode.com/problems/minimum-moves-to-reach-target-score/)

```typescript
function minMoves(target: number, maxDoubles: number): number {
    let count = 0;
    while (target > 1 && maxDoubles > 0) {
        maxDoubles--;
        if (target % 2 === 0) {
            count += 1;
        } else {
            count += 2;
        }
        target >>= 1;
    }
    return count + (target - 1);
};
```

## 2200s

### 2221 Find Triangular Sum of an Array

2023.10.17 - It is marked medium, but it is actually easy. It took me 1 minute.

```javascript
/**
 * @param {number[]} nums
 * @return {number}
 */
var triangularSum = function(nums) {
    if(nums.length === 1) {
        return nums;
    }
    const next = [];
    for(let i = 0; i < nums.length - 1; i++) {
        next.push((nums[i] + nums[i+1]) % 10);
    }
    return triangularSum(next);
};

```

### 2243 Calculate Digit Sum of a String

2023.10.17 - easy; but took me 5 minutes to figure out the problem statement

```javascript
/**
 * @param {string} s
 * @param {number} k
 * @return {string}
 */
var digitSum = function(s, k) {
    const len = s.length;
    if(len <= k) {
        return s;
    }
    s = s.split('');
    const newS = [];
    for(let i = 0; i < len; i += k){
        newS.push(s.slice(i, i + k));
    }
    const p1 = newS
        .map(n => n.map(i => parseInt(i)).reduce((a, c) => a + c, 0))
        .reduce((a, c) => a + c, "");
    
    return digitSum(p1, k);
};
```

## 3000s

### [3042. Count Prefix and Suffix Pairs I](https://leetcode.com/problems/count-prefix-and-suffix-pairs-i/)

Brute force

```typescript
function countPrefixSuffixPairs(words: string[]): number {
    let count = 0;
    for (let i = 0; i < words.length - 1; i++) {
        const a = words[i];
        for (let j = i + 1; j < words.length; j++) {
            const b = words[j];
            if (b.startsWith(a) && b.endsWith(a)) {
                count++;
            }
        }
    }
    return count;
};

```

## 3200s

### [3280. Convert Date to Binary](https://leetcode.com/problems/convert-date-to-binary/)

```typescript
// 2026.02.21 | easy 
function convertDateToBinary(date: string): string {
    return date
        .split("-")
        .map(x => parseInt(x).toString(2))
        .join("-");
};
```

## 3600s

### [3666. Minimum Operations to Equalize Binary String](https://leetcode.com/problems/minimum-operations-to-equalize-binary-string/)
#leetcode/hard  #techniques/bfs 
