# Extra 14: generating load

Replace the URL with your own route and run this in a terminal:

    while true; do curl -s https://tst-alm-workshop-2026-app-<your-namespace>.apps.<cluster>/workshop > /dev/null; done

In a second terminal:

    oc get hpa -w

After a minute or two the CPU target goes above 50% and the replicas go up to 3. Stop the loop and they go back to 1 after about 5 minutes (the default scale-down window).

The CPU request is small (10m) on purpose, so a single curl loop is enough to cross the target.
