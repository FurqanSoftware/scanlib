import sys

tokens = iter(sys.stdin.read().split())

N = int(next(tokens))
A = [0] * N
s = 0
for i in range(N):
	A[i] = int(next(tokens))
	s = s + A[i]
