
# PROGRESS:

## TODO multi-arch builds:
drwxr-xr-x   7 mjb  staff  224  1 Aug  2024 httpd.py/
drwxr-xr-x  15 mjb  staff  480  1 Aug  2024 labs.py/
drwxr-xr-x   7 mjb  staff  224  1 Aug  2024 mkdocs.py/
drwxr-xr-x  20 mjb  staff  640  1 Aug  2024 simple-webslides.py/
drwxr-xr-x  11 mjb  staff  352  1 Aug  2024 kubectl-proxy/
drwxr-xr-x   7 mjb  staff  224  1 Aug  2024 kube-python-client/
drwxrwxr-x   5 mjb  staff  160  1 Aug  2024 ubuntu-plus-packages/
drwxr-xr-x  11 mjb  staff  352  2 Aug  2024 ubuntu-sshd/
drwxr-xr-x@  4 mjb  staff  128 30 Oct  2025 mkdocs-material/
drwxr-xr-x@  9 mjb  staff  288  4 Aug 11:46 kube-tools/

drwxr-xr-x@  3 mjb  staff   96  5 Dec  2025 ARCHIVED/

## DONE multi-arch builds:
drwxr-xr-x@ 14 mjb  staff  448 25 Nov 20:16 demo-images.go/
drwxr-xr-x  26 mjb  staff  832 25 Nov 22:04 flask-redis-microservice.py/
drwxr-xr-x  21 mjb  staff  672 25 Nov 22:34 k8s-demo.py/

# TODO: Integrate "docker build" tips from
- https://blog.devops.dev/your-docker-image-is-1-2-gb-because-you-stopped-reading-tutorials-in-2019-e31b314b14de
- https://docs.google.com/document/d/1B7cxXsEwQJY9sW5ROeo5S5fxAniJ6n-eznCXqSKXX3E/edit?tab=t.0

# TODO: Integrate multi-arch build tips from
- 

# TODO: in kube-tools image - add cli/tui tools
- add kubectl
- add lfk
- add k9s
- add ...

## -- OLD --------------------------------------------------------------------------------

# TODO:
Provide common build utilities
Make images multi-platform builds
Cleanup scripts
Best practices
Merge in kubectl-proxy, K8sPythonClient (from labs-private)
Merge in kubeview - or just reuse container build (kubeapi-proxy, or K8SPythonCLient) ??

# TO CHECK:

Missing files to be added, licenses ok?


Changes not staged for commit:
  (use "git add/rm <file>..." to update what will be committed)
  (use "git restore <file>..." to discard changes in working directory)
	deleted:    docker-demo.go/static/font/LigatureSymbols-2.11.eot
	deleted:    docker-demo.go/static/font/LigatureSymbols-2.11.svg
	deleted:    k8s-demo.go/banner-container/static/img/404_red.jpg
	deleted:    k8s-demo.go/banner-container/static/img/quiz_blue.png
	deleted:    k8s-demo.go/static/font/LigatureSymbols-2.11.eot
	deleted:    k8s-demo.go/static/font/LigatureSymbols-2.11.svg
	deleted:    k8s-demo.go/static/font/LigatureSymbols-2.11.ttf
	typechange: k8s-demo.py/httpd.py
	deleted:    k8s-demo.py/static/font/LigatureSymbols-2.11.eot
	deleted:    k8s-demo.py/static/font/LigatureSymbols-2.11.svg
	deleted:    k8s-demo.py/static/font/LigatureSymbols-2.11.ttf
	typechange: labs.py/httpd.py
	deleted:    labs.py/static/font/LigatureSymbols-2.11.eot
	deleted:    labs.py/static/font/LigatureSymbols-2.11.svg
	deleted:    labs.py/static/font/LigatureSymbols-2.11.ttf
	deleted:    simple-webslides.py/static/css/webslides.css
	deleted:    simple-webslides.py/static/images/city.jpg
	deleted:    simple-webslides.py/static/images/city_small.jpg
	deleted:    simple-webslides.py/static/images/city_small_dark.jpg
	deleted:    simple-webslides.py/static/images/countryside.jpg
	deleted:    simple-webslides.py/static/images/countryside_small.jpg
	deleted:    simple-webslides.py/static/images/countryside_small_dark.jpg
	deleted:    simple-webslides.py/static/images/ocean.jpg
	deleted:    simple-webslides.py/static/images/ocean_small.jpg
	deleted:    simple-webslides.py/static/images/ocean_small_dark.jpg
	deleted:    simple-webslides.py/static/images/park.jpg
	deleted:    simple-webslides.py/static/images/park_small.jpg
	deleted:    simple-webslides.py/static/images/park_small_dark.jpg
	deleted:    simple-webslides.py/static/js/webslides.js

no changes added to commit (use "git add" and/or "git commit -a")
