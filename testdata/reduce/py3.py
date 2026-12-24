import sys

tokens = iter(sys.stdin.read().split())

N = int(next(tokens))
s = 0
for i in range(N):
	A = int(next(tokens))
	s = s + A
