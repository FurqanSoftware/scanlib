_ = None
N = int(input())
big = false
odd = false
if N>1000:
	big = true
	A = list(map(int, input().split()))
elif N==0||N==1:
	big = false
else:
	if _ == None: _ = input().split()
	M = int(_.pop(0))
	odd = M-5000000000/2*2!=M-5000000000
	_ = None
