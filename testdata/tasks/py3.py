import sys

tokens = iter(sys.stdin.read().split())

T = int(next(tokens))
for i in range(T):
	n = int(next(tokens))
	for j in range(n):
		k = next(tokens)
		m = int(next(tokens))
		d = [""] * m
		for u in range(m):
			d[u] = next(tokens)
	q = int(next(tokens))
	for j in range(q):
		k = next(tokens)
