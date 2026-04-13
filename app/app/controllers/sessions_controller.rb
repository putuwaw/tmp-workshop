class SessionsController < ApplicationController
  def new
    redirect_to root_path if logged_in?
  end

  def create
    response = BackendService.new.login(params[:email], params[:password])

    if response.success?
      session[:access_token] = response.parsed_response["access_token"]
      session[:refresh_token] = response.parsed_response["refresh_token"]
      redirect_to root_path, notice: "Logged in successfully!"
    else
      flash.now[:alert] = response.parsed_response["error"] || "Invalid credentials"
      render :new, status: :unauthorized
    end
  end

  def destroy
    session.delete(:access_token)
    session.delete(:refresh_token)
    redirect_to login_path, notice: "Logged out successfully!"
  end
end
