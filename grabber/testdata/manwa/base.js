/* sanitized excerpt of /static/assets/js/base.js (the AES_KEY line is the
   published key the reader uses for its image layer) */
var BaseUtil = {
    AES_KEY: '11112222333344445555666677778888',
    getSecureImageUrl: function (url) {
        if (url.indexOf('en_images') === -1) return url;
        return url;
    }
};
