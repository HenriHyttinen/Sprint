input=$1
if [[ $input -gt 100 ]]; then
input=100
fi
for i in $(seq $input)
do
printf "$i times I've printed henrijuhanihyttinen\n"
done