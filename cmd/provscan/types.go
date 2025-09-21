package main

type (
	Output struct {
		Kind    string      `json:"kind"`
		Items   interface{} `json:"items,omitempty"`
		Image   string      `json:"image,omitempty"`
		Results interface{} `json:"results,omitempty"`
		Error   string      `json:"error,omitempty"`
	}

	GoModule struct {
		Path     string `json:"path"`
		Version  string `json:"version,omitempty"`
		Indirect bool   `json:"indirect,omitempty"`
	}

	NpmPackage struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	}

	ImageVerification struct {
		Image              string `json:"image"`
		SignatureVerified  bool   `json:"signatureVerified"`
		ProvenanceVerified bool   `json:"provenanceVerified"`
		SignatureOutput    string `json:"signatureOutput,omitempty"`
		ProvenanceOutput   string `json:"provenanceOutput,omitempty"`
	}

	NpmAuditSignaturesResult struct {
		Ran              bool   `json:"ran"`
		Ok               bool   `json:"ok"`
		Summary          string `json:"summary,omitempty"`
		RawOutput        string `json:"rawOutput,omitempty"`
		Error            string `json:"error,omitempty"`
		NpmNotFound      bool   `json:"npmNotFound,omitempty"`
		WorkingDirectory string `json:"workingDirectory,omitempty"`
	}
)
