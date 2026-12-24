import sys

tokens = iter(sys.stdin.read().split())

N = int(next(tokens))
big = False
odd = False
M = 0
if N > 1000:
	big = True
	A = [0] * N
	for i in range(N):
		A[i] = int(next(tokens))
elif N == 0 or N == 1:
	big = False
else:
	M = int(next(tokens))
	odd = (M - 5000000000) // 2 * 2 != M - 5000000000
