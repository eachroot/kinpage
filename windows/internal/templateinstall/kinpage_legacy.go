package templateinstall

// Compact LF-normalized SHA-256 fingerprints for retired KinPage v1 and v2
// built-in templates (including v0.2.0 metadata/file variants). Sites using
// verified v1/v2 installs continue to pass Verify and render via v3 in
// PrepareForRender without bundling duplicate v1/v2 template trees.
type kinpageLegacyTheme struct {
	metaDigests []string
	templates   map[string]string
	assets      map[string]string
}

type kinpageLegacyVersion struct {
	name            string
	commonTemplates map[string]string
	commonAssets    map[string]string
	themes          map[string]kinpageLegacyTheme
}

var kinpageLegacyVersions = []kinpageLegacyVersion{
	{
		name: "v2",
		commonTemplates: map[string]string{
			"archive.html":             "051dfa7d037dcd14c4b92ff535d561ddf7cd722f0ef35cba59d00746c711c82a",
			"base.html":                "6d7b386f8fc7e6d6e142e768f100ab01818b4b16d0f9e871d2366beb32ee507c",
			"blog.html":                "2a904c421f1b5d08eeeab4fe81a6cfb5103b201bc5be1d546f7808f48e09ac73",
			"index.html":               "8019ceba1d8c4f8f12801c384caa96ce47e3e5f1d74b061f8cb44bd10fe8eeb9",
			"modules/entry_image.html": "44ea7d5a21c29bd20f9510a6ab3b15c88170f580bf3ceb6100e688b81393f538",
			"modules/entry_meta.html":  "ba5e8949f149cb187533fbc8a3b3410788ea8d446d1461f321d5376efe4dd64e",
			"modules/entry_tags.html":  "a8a4370c98505cb9f9e82a182e6ddf84f38cfd664363251f5b28ed84a2084475",
			"modules/header.html":      "e009622cb43c6718faf09bd93348c694e0a8647f62484506a9a24ce08315eaf6",
			"tags.html":                "b3a2f4efb2fd53fe956e8aba127bfcd0c339b3f8fabfaa7560a8dc1916a299d0",
		},
		commonAssets: map[string]string{
			"base.css": "8adc536f12fa89c8bb8bf6e45e53e62a67c2535277bddf4e79ae30411c6f37ca",
		},
		themes: map[string]kinpageLegacyTheme{
			"gazette": {
				metaDigests: []string{"228803c3f12480af3a9927a4845be459bfc532f3037b7bea3c63ae37d5ed3a58", "41ab91d878c8d9eb7c124ea7a73473ab88102bf948329811018ce90a4211a19b"},
				templates: map[string]string{
					"home.html": "264c189802710b0531f5751d2115b5d18c1d55b2d21ef63bfba83ba496b71410",
				},
				assets: map[string]string{
					"style.css": "b40ad3a7f278987ff92e03c43999df42ef09ac446a76020d6a0fbd8eef1a1512",
				},
			},
			"folio": {
				metaDigests: []string{"e413c080f178c22c0c6c2f0b72e22dcd83d87d18a452596138fdc6d5ed665b1a", "7bb021dbab5f45861c1e65fc2d1d8291f99235c324765fa6bd2f1f7c0b124880"},
				templates: map[string]string{
					"home.html": "95c7ab39fe2aeb6878526dc6e6152a8ea4885e09efb9d2d830763a27d86382f1",
				},
				assets: map[string]string{
					"style.css": "2372dde0c801b8760df26088c3a39662b08b13a7805860ce396b65142ca7e4fb",
				},
			},
			"notebook": {
				metaDigests: []string{"3054906f0f2ef43bbc47ff0b01cd819bf3a0d94bd48e567f6ec9a3f28f34483e", "020c3a58fdff8a430ecf06f5a8c1222dd31cb8ff2bdde65920d32c2a7494e7b6"},
				templates: map[string]string{
					"home.html": "753088c761ad40f8ace68cc6dfbe681ea41e57753c6ab4e596c76c09d9313422",
				},
				assets: map[string]string{
					"style.css": "b3396e36ff86f261bd802025594faaaa016f13de415f4e5fc029fdc3e061de5b",
				},
			},
			"dispatch": {
				metaDigests: []string{"3b466232fc78a6c78ecde7b960ea52da80e4c22c772e228d3eb86c09ded680e8", "c5432e989cd62c6448c270e6def0cf61c57f1c3ce96ed972a3e06e0cd666b339"},
				templates: map[string]string{
					"home.html": "0aac7602c0bdd51dee9fe26e33de169da099ec6f0eeeb9f7be6e45023d83671f",
				},
				assets: map[string]string{
					"style.css": "b0d86793dd7675f1c4318fd7eed30599dbdb2c709d513d885a9e798fb423a32f",
				},
			},
			"revision": {
				metaDigests: []string{"e4f501d1ce39033aa0f7b4501e0b2f3d0a10eb92b04ac85fb80c73bae1bab968", "afeaabfd25dbbf8c085780b914b16d77e6a80c6664504298de590428e01a01c6"},
				templates: map[string]string{
					"home.html": "b39f58c2e6f8c4a9f8567269ffdf1fdcd596b87b0118939299f2718360559efe",
				},
				assets: map[string]string{
					"style.css": "d117ba3d24c8b5a930dbb6f83aceb41f03ee0a935b5b71de1f4affe03a4afe65",
				},
			},
			"airwaves": {
				metaDigests: []string{"9aa5ee18d9bb698b34dea5503964a013e0ab70bb23bea8f64835bf8813058348", "af22705b530d2eec3106b20844ab0e2b68342141774c3146fd3abb09807b7a45"},
				templates: map[string]string{
					"home.html": "2be484eee319a5dc930a0284c69ce67ad095a7d040cabb0bc734152eb4bfc35b",
				},
				assets: map[string]string{
					"style.css": "01451d90b3938d6db229830ae8923a26e73d7da32f55b800499521f6c9770e8f",
				},
			},
			"waypoint": {
				metaDigests: []string{"06f45e684f35a56d1657a362bf92aa610b1da74fd05dc3a0187641b3befee7f6", "6ef539381cb99e04730da9cb98f95096856fab3e6438f6399e9cd5ba71fcad3a"},
				templates: map[string]string{
					"home.html": "3f8d3e1cc3c46bf6224b81f2f9ee8d18be40be3a6b301431367fc60e24ff22c7",
				},
				assets: map[string]string{
					"style.css": "1e8ccf23a1737e40959842d40fe8e6d7785d714c32245e83390398e5cd253e32",
				},
			},
			"linkshelf": {
				metaDigests: []string{"20ea990f12d9989eb8cc8dd425a4595d7b418d4617dac57a68c2690ef942f8e2", "04f72a4b0e2e5c5ca5512678a87fe274d0f1bc2577d5d8f5b685f526ccc386f2"},
				templates: map[string]string{
					"home.html": "2fff79e5e963c49ef4a88f46b1df544b8de6c64b00f0037908c06bd9086118b8",
				},
				assets: map[string]string{
					"style.css": "68b3b6ba47a2f06ac8b8a1bd69e400f72fbade8b0deb6d5611591ece4be27f2d",
				},
			},
		},
	},
	{
		name: "v1",
		commonTemplates: map[string]string{
			"archive.html":             "051dfa7d037dcd14c4b92ff535d561ddf7cd722f0ef35cba59d00746c711c82a",
			"base.html":                "6d7b386f8fc7e6d6e142e768f100ab01818b4b16d0f9e871d2366beb32ee507c",
			"blog.html":                "2a904c421f1b5d08eeeab4fe81a6cfb5103b201bc5be1d546f7808f48e09ac73",
			"index.html":               "8019ceba1d8c4f8f12801c384caa96ce47e3e5f1d74b061f8cb44bd10fe8eeb9",
			"modules/entry_image.html": "44ea7d5a21c29bd20f9510a6ab3b15c88170f580bf3ceb6100e688b81393f538",
			"modules/entry_meta.html":  "3f43ee9155d3a9085f1d7fcd866bb9dc9eeb5c44acde38fa4a25df9b04eb1fe7",
			"modules/entry_tags.html":  "a8a4370c98505cb9f9e82a182e6ddf84f38cfd664363251f5b28ed84a2084475",
			"modules/header.html":      "801c10220264045906a90a4480098f49070bf1c98dd812164338fd96bcaf25ec",
			"tags.html":                "b3a2f4efb2fd53fe956e8aba127bfcd0c339b3f8fabfaa7560a8dc1916a299d0",
		},
		commonAssets: map[string]string{
			"base.css": "b3bca64938ff9efaa692a15093885d797d4952352b30fc447c1160114561e5b7",
		},
		themes: map[string]kinpageLegacyTheme{
			"gazette": {
				metaDigests: []string{"8a1f1866d322b7c989aa53022dbda24d5e8c844b1d6baa91b67236cd1e693d39", "0d09e457b8b845ab4fb907fe015cdb2b79ad70bead008b13aee86355ab237732"},
				templates: map[string]string{
					"home.html": "264c189802710b0531f5751d2115b5d18c1d55b2d21ef63bfba83ba496b71410",
				},
				assets: map[string]string{
					"style.css": "a4944d3a87bde5744c4c64f0333dbe630ab2c635e03f6beae1b78bd671b8e0c4",
				},
			},
			"folio": {
				metaDigests: []string{"e203e2f1c76a6856f2846202ec60a4d6f605259691e4f1cf72c703b6dfc60380", "256d4673c8e753c93d3e4e3fe6c1fff44c8caf2c07b30f3be7b27ffca537e1d4"},
				templates: map[string]string{
					"home.html": "95c7ab39fe2aeb6878526dc6e6152a8ea4885e09efb9d2d830763a27d86382f1",
				},
				assets: map[string]string{
					"style.css": "c94752dcee3fd4fcd715f2b6c4a01f267d9f88bcce2a7dae1f5f312c27b8d56f",
				},
			},
			"notebook": {
				metaDigests: []string{"59ff8a3ba5b2daae27903ebb1b0925d36e69bae8f9c55fe206c9ff0e3f847a8d", "84dea49480d4fc7146b298de832b3e349f5683dc3610b0da959da9eabdbdb441"},
				templates: map[string]string{
					"home.html": "d3f3b16174c3826ffadca337e9bcdeb6cb0412c52d0a12710dd838889ef06078",
				},
				assets: map[string]string{
					"style.css": "7089a2022a719fde8839358f16eb4e04fe8f0d6aa339317afd7bf5d5b8e6bc2e",
				},
			},
			"dispatch": {
				metaDigests: []string{"e9e07bc07b38a10bf3ab4676b38e5cfc186485495797596b8a157098e2c5d5ec", "ec712989134a13e0faae9b5d42d82536a4f63f7dc5b2e39e8ab687c8ee6d8651"},
				templates: map[string]string{
					"home.html": "0aac7602c0bdd51dee9fe26e33de169da099ec6f0eeeb9f7be6e45023d83671f",
				},
				assets: map[string]string{
					"style.css": "b44d394cb2e64201913651b70da72ed89bcc2d1a0594f819ad76b1a528172571",
				},
			},
			"revision": {
				metaDigests: []string{"f9e391509084b88c20f910bcd307ccaf35d2986e3ab9a336f6b2f4fe757080cd", "3fdde022ca24a7882e4345254b7b3d70ad4824ebf6b21f9ed4bac86a322f26ff"},
				templates: map[string]string{
					"home.html": "b39f58c2e6f8c4a9f8567269ffdf1fdcd596b87b0118939299f2718360559efe",
				},
				assets: map[string]string{
					"style.css": "376e628e73cd5a1f659c97812b8facd03fd9f867c4a39808158d286dfe1f5efd",
				},
			},
			"airwaves": {
				metaDigests: []string{"300b55f5be4901c2b64c763626765a14e922838a43d05d64cc50b79d044ee129", "4dd29719fa2432b22189c9eb4e51f977117b1102a850653686412e32f828c857"},
				templates: map[string]string{
					"home.html": "2be484eee319a5dc930a0284c69ce67ad095a7d040cabb0bc734152eb4bfc35b",
				},
				assets: map[string]string{
					"style.css": "ad7a98e790a8feb99b78c2d9ba12c13923aefc98912ad978bbc161e2d163cb42",
				},
			},
			"waypoint": {
				metaDigests: []string{"16bfac0217168c980d9fabc54c5f2e41e1926fac6850627c9e8d057c42891f40", "24cd81508976529ca29a09c218d1cc372e122f691874de3ae3d817a49954c0a9"},
				templates: map[string]string{
					"home.html": "3f8d3e1cc3c46bf6224b81f2f9ee8d18be40be3a6b301431367fc60e24ff22c7",
				},
				assets: map[string]string{
					"style.css": "50b54631fbc552ec4a766cd468426d88492be6b1247505bb4d66e265279cfcbb",
				},
			},
			"linkshelf": {
				metaDigests: []string{"d5378a377ab85cd52e0059d2b9936374be4420287b9d5f6b87e5b3b8373eebaa", "ed9f2a315ed390fade0ddad1492fe748155e9f8a2c90420cdc5c3b3a4f557dba"},
				templates: map[string]string{
					"home.html": "8e4f5b43ffb2afd4367bdb3f14a14cce9b16ae1197440ad16ed2453b68d8eb52",
				},
				assets: map[string]string{
					"style.css": "9a99cbbcca351e44b94b93eb4a46c8b99f6b7dcddd0420102a157730a7781100",
				},
			},
		},
	},
}
