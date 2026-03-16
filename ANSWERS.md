# Part 1: Code Review

## High Severity

| Line       | Issue                | Risk                                                                                         | Recommended Fix                                                        |
| ---------- | -------------------- | -------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------- |
| **38, 43** | **SQL Injection**    | Attacker can execute arbitrary DB commands via the email or role fields.                     | Use parameterized queries (e.g., `cur.execute("...", (email, role))`). |
| **16**     | **Timing Attack**    | Standard `==` comparison allows an attacker to "guess" the signature character-by-character. | Use `hmac.compare_digest()` for constant-time comparison.              |
| **13**     | **Insecure Hashing** | SHA256(secret + body) is vulnerable to length-extension attacks.                             | Implement standard HMAC-SHA256.                                        |

## Medium Severity

- **Line 43 | Missing "Upsert" Logic:** The code performs a standard `INSERT`. This will cause errors on duplicate users or create redundant data.
- **Fix:** Use `INSERT ... ON CONFLICT(email) DO UPDATE`.
- **Line 9 | Hardcoded Fallback:** Defaulting to "dev-secret" is dangerous. If the environment variable fails to load in production, the system stays open with a known key.
- **Fix:** Force the app to crash on startup if `WEBHOOK_SECRET` is missing.

## Low Severity

- **Redundant Decoding:** The raw payload is decoded to UTF-8 three separate times.
- **Fix:** Decode once at the top of the function and reuse the string.
- **Resource Management:** Database connections are opened (`get_db()`) but never explicitly closed, potentially leading to memory leaks or connection exhaustion.

---

### AI Usage & Reflections (Code Review)

- **Prompt 1:** "Review this Python Flask webhook code for security vulnerabilities: [Code Snippet]"
- **Goal:** I wanted to perform a comprehensive security audit. Having worked with web applications and databases, I immediately flagged the SQL Injection vulnerability in the f-strings manually. I used the AI to confirm my finding and to see if it could identify more subtle vulnerabilities that I might have missed.
- **Result:** It confirmed the SQL Injection and introduced me to the Timing Attack vulnerability regarding the signature comparison, a specialized security concept I had not considered.
- **Re-prompting:** Yes. While it was strong on security, it initially overlooked the specific business logic requirement to "upsert" data.
- **Change in Approach:** I provided a second, specific prompt: "Does this code correctly handle the 'upsert' requirement mentioned in the task?" This forced the AI to cross-reference the code against the original technical requirements.
- **Prompt 2:** "Perform one final, comprehensive security and logic review on this code. Are there any remaining edge cases or vulnerabilities? [Code Snippet]"
- **Goal:** I wanted to ensure that after addressing the initial findings, no secondary issues remained.
- **Result:** It performed a final scan and found no further critical issues, giving me confidence in the completeness of my review.

---

# Part 2: Coding Phase

## Follow-up Questions

**How far were you able to get with the exercise?** I was able to complete a fully functional, container-ready web application. This includes a modern frontend built with Vue 3, TypeScript, and Vite (utilizing shadcn-vue for a professional UI) and a robust backend API built with Go (Fiber). I successfully implemented the core arithmetic operations, a responsive UI, and a clear API contract between the client and server.

**What challenges did you encounter in the process?** The main challenge was implementing a safe mathematical expression evaluator. I wanted to avoid dangerous functions like `eval()` in JavaScript or similar execution functions in Go. I chose to implement a parser that strictly handles arithmetic tokens to mitigate any risk of Remote Code Execution (RCE). Another challenge was managing the time constraint while using a more sophisticated stack (Go + Vue), which I managed by focusing on clean architecture over unnecessary complex features.

**If you were given unlimited time, what additional functionality would you include?**

- **Scientific Mode:** Add support for trigonometric functions, square roots, and powers.
- **User Accounts & Cloud History:** Allow users to log in to save and sync their calculation history across devices.
- **Comprehensive Testing:** Implement a full suite of unit tests for the Go calculation engine and E2E tests for the Vue frontend using Playwright.
- **Advanced Security:** Implement rate limiting on the API to prevent DoS attacks and add CSRF protection for the calculation endpoints.

---

## AI Usage & Reflections (Coding Phase)

- **What did the AI do well?** The AI was excellent at generating boilerplate for the shadcn-vue components and helping me quickly structure the Go Fiber routing. It served as a fast reference for syntax, allowing me to focus on the logic and security of the application.
- **What did the AI do poorly?** It occasionally suggested insecure methods for parsing expressions (like using external shells or broad regex) which I had to reject. It also struggled with the specific TypeScript configuration for the Vite proxy, requiring me to manually debug the `vite.config.ts` to ensure the frontend could communicate with the Go backend correctly.
- **How did you change your approach to improve output?** I shifted from asking broad questions like "How do I build a calculator?" to highly specific, modular prompts like "How do I safely tokenize an arithmetic string in Go without using external libraries?" This narrowed the AI's focus and forced it to provide safer, more specific code snippets.

---

## Additional Thoughts

- **Tech Stack Choice:** I chose Go for the backend primarily because it is the language I am most experienced and comfortable with, allowing me to build a secure, high-performance API quickly. It also aligns well with security-conscious development. I paired this with Vue/TS on the frontend to demonstrate my ability to build modern, maintainable, and type-safe user interfaces.
- **Security Focus:** I treated the "Expression" input as untrusted data. Even in a simple calculator app, I believe it is vital to demonstrate a "Security by Design" mindset, ensuring that the backend validates and sanitizes every input before processing to prevent injection or execution attacks.
- **Overall Experience:** I enjoyed the challenge of balancing a 1-hour time limit with the desire to produce a "production-ready" feel. It was a great exercise in prioritizing the most impactful features: security, UI polish, and a clean API, under a strict deadline.
