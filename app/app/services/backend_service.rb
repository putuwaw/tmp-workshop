class BackendService
  include HTTParty
  base_uri ENV.fetch("BACKEND_URL", "http://localhost:8080")

  def initialize(token = nil)
    @options = {
      headers: {
        "Content-Type" => "application/json"
      }
    }
    @options[:headers]["Authorization"] = "Bearer #{token}" if token
  end

  def login(email, password)
    self.class.post("/login", body: { email: email, password: password }.to_json, headers: { "Content-Type" => "application/json" })
  end

  def refresh(refresh_token)
    self.class.post("/refresh", body: { refresh_token: refresh_token }.to_json, headers: { "Content-Type" => "application/json" })
  end

  def upload_csv(uploaded_file)
    # HTTParty handles multipart if body is a hash with a File object
    self.class.post("/api/upload", {
      headers: { "Authorization" => @options[:headers]["Authorization"] },
      body: {
        file: File.open(uploaded_file.tempfile.path)
      }
    })
  end

  def get_transactions
    self.class.get("/api/transactions", @options)
  end

  def get_visualization
    self.class.get("/api/visualization", @options)
  end
end
