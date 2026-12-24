_ = None
N, Q = map(int, input().split())
A = list(map(int, input().split()))
for i in range(0, Q):
	if _ == None: _ = input().split()
	q = int(_.pop(0))
	if q==1:
		if _ == None: _ = input().split()
		P = int(_.pop(0))
		C = int(_.pop(0))
		_ = None
	elif q==2:
		if _ == None: _ = input().split()
		L = int(_.pop(0))
		R = int(_.pop(0))
		K = int(_.pop(0))
		_ = None
