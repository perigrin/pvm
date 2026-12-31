# reports of flow and of infer over all files
S=/tmp/claude-0/s/688227450205/scratchpad/fu
sh $S/run8.sh
cp $S/all8.lst $S/rep.files
sh $S/inf.sh
echo done >> $S/inf.txt
