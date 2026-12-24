import sys

tokens = iter(sys.stdin.read().split())

N = int(next(tokens))
Q = int(next(tokens))
A = [0] * N
for i in range(N):
	A[i] = int(next(tokens))
for i in range(Q):
	P = 0
	C = 0
	L = 0
	R = 0
	K = 0
	q = int(next(tokens))
	if q == 1:
		P = int(next(tokens))
		C = int(next(tokens))
	elif q == 2:
		L = int(next(tokens))
		R = int(next(tokens))
		K = int(next(tokens))
