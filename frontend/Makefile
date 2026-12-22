PKG_NAME=lanlookout
USR_NAME=sarat03

build:
	npm run build && \
	rm ../backend/internal/web/public/assets/* && \
	cp -r dist/assets ../backend/internal/web/public

replace:
	cd ../backend/internal/web/public/assets/ && \
	cat index.js | sed 's/assets/fs\/public\/assets/g;s/http:\/\/0.0.0.0:8840//' > tmp && \
	mv tmp index.js

# Themes and icons, so the UI needs no CDN. Run after updating bootswatch or bootstrap-icons.
# Google Fonts imports are dropped: themes fall back to their next font.
PUB=../backend/internal/web/public
vendor:
	rm -rf $(PUB)/themes $(PUB)/icons
	mkdir -p $(PUB)/themes $(PUB)/icons/fonts
	for t in node_modules/bootswatch/dist/*/; do \
		sed -E 's/@import url\([^)]*\);?//g' $$t/bootstrap.min.css | gzip -9n > $(PUB)/themes/$$(basename $$t).css.gz; \
	done
	cp node_modules/bootswatch/LICENSE $(PUB)/themes/LICENSE
	cp node_modules/bootstrap-icons/LICENSE $(PUB)/icons/LICENSE
	cp node_modules/bootstrap-icons/font/bootstrap-icons.min.css $(PUB)/icons/
	cp node_modules/bootstrap-icons/font/fonts/bootstrap-icons.woff2 $(PUB)/icons/fonts/

all: build replace