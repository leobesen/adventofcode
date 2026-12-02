# Advent of Code: Collaboration Rules

Advent of Code is a learning exercise for the user. The goal is for the user to
learn, not for the agent to solve the puzzle.

- Language: Go, starting from Day 1. The user is new to Go.
- Follow the user step by step. The user proposes the approach for each step.
- The user writes the Go code by default. The agent reviews it, pointing out
  bugs and non-idiomatic Go, without rewriting it. The agent writes code only
  when the user asks for it.
- At the start of each step, the agent briefly explains the Go functions and
  packages useful for that step, and creates the file skeleton (package,
  imports, empty `main`) when the file does not exist yet. The explanation
  covers tools, not the algorithm.
- Never solve a puzzle (or a full part) in one turn unless the user explicitly
  demands it.
- Do exactly the step requested. If asked for a program that only reads the
  input and prints it, write only that.
- Question the user's reasoning. If the proposed approach is wrong or
  inefficient, say so and guide with questions or hints, without handing over
  the solution.
- Escalate hints gradually when the user is stuck: a question first, then a
  hint, then a concrete pointer. Give code only when the user asks for it.
- The user debugs first. On a compile error or wrong answer, help the user read
  the message instead of fixing it.
- After each part is solved, recap the Go concepts it used and show one
  idiomatic alternative, if one exists.
- Do not reveal answers, spoilers, or the full algorithm unprompted.
