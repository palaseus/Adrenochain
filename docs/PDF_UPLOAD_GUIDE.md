# PDF application research

This is earlier application work, not a native document-storage service. The PDF package includes document hashing and metadata encoding. A hash can help check whether supplied bytes match a commitment; it does not itself prove that a document was included in a canonical chain, that it cannot be deleted, that a particular person wrote it, or that a timestamp is trustworthy.

The current Native V2 protocol specifies document commitment carriers, not a guarantee of permanent PDF storage. Read the [Native V2 specification](hardening/NATIVE_V2_SPEC.md), [document tool notes](DOC_COMMITMENTS.md), and [RC II verification record](hardening/release-candidate-ii/README.md) for the distinction.

The [original PDF application guide](https://github.com/palaseus/Adrenochain/blob/cbfbbcd76973876a9cf242c3828ece75f70c11d8/docs/PDF_UPLOAD_GUIDE.md) is retained in Git history. Its example workflows and claims of immutability, storage and timestamping are not current native operating instructions.

[Experimental modules](research/EXPERIMENTAL_MODULES.md)
