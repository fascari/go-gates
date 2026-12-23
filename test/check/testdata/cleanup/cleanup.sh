trap 'touch cleaned; exit 0' TERM
sleep 30 &
echo $! > pid
touch started
wait
