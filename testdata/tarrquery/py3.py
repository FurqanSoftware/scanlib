import sys

tokens = iter(sys.stdin.read().split())

T = int(next(tokens))
for i in range(T):
	n = int(next(tokens))
	q = int(next(tokens))
	A = [0] * n
	for j in range(n):
		A[j] = int(next(tokens))
	for j in range(q):
		x = 0
		y = 0
		idx = 0
		c = int(next(tokens))
		if c == 1:
			x = int(next(tokens))
			y = int(next(tokens))
		elif c == 2:
			idx = int(next(tokens))
