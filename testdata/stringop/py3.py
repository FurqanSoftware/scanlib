import sys

tokens = iter(sys.stdin.read().split())

N = int(next(tokens))
Q = int(next(tokens))
for i in range(N - 1):
	U = int(next(tokens))
	V = int(next(tokens))
for i in range(Q):
	op = next(tokens)
	A = 0
	B = 0
	if op == "Add":
		A = int(next(tokens))
		B = int(next(tokens))
	elif op == "Remove":
		A = int(next(tokens))
		B = int(next(tokens))
