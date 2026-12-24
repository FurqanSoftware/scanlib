N, M = map(int, input().split())
G = [[0] * M for _ in range(N)]
for i in range(N):
	G[i] = list(map(int, input().split()))
