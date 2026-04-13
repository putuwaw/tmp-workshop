class DashboardController < ApplicationController
  before_action :require_login

  def index
    @transactions_response = backend_service.get_transactions
    if @transactions_response.success?
      @transactions = @transactions_response.parsed_response || []
    else
      flash.now[:alert] = "Failed to fetch transactions."
      @transactions = []
    end
  end

  def upload
    if params[:file].present?
      response = backend_service.upload_csv(params[:file])

      if response.success?
        redirect_to root_path, notice: "CSV uploaded and processed successfully!"
      else
        redirect_to root_path, alert: "Failed to upload CSV: #{response.parsed_response['error']}"
      end
    else
      redirect_to root_path, alert: "Please select a file to upload."
    end
  end

  def visualization
    @viz_response = backend_service.get_visualization
    if @viz_response.success?
      data = @viz_response.parsed_response
      @total_transactions = data["total_transactions"] || 0
      @total_revenue = data["total_revenue"] || 0
      
      # Prepare chart data in the controller (Best practice: Skinny Views)
      @daily_counts = data["daily_volume"]&.map { |v| [v["date"], v["count"]] }.to_h || {}
      @daily_revenue = data["daily_volume"]&.map { |v| [v["date"], v["total"]] }.to_h || {}
      @category_revenue = data["revenue_by_category"]&.map { |v| [v["category"], v["revenue"]] }.to_h || {}
      @operator_market_share = data["market_share_by_operator"]&.map { |v| [v["operator"], v["count"]] }.to_h || {}
    else
      flash.now[:alert] = "Failed to fetch visualization data."
      @total_transactions = 0
      @total_revenue = 0
      @daily_counts = {}
      @daily_revenue = {}
      @category_revenue = {}
      @operator_market_share = {}
    end
  end
end
