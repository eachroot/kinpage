import { schnorr } from "@noble/curves/secp256k1.js";

globalThis.kinpageNostrVerify = schnorr.verify;
