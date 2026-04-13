class ApplicationController < ActionController::Base
  helper_method :current_user_token, :logged_in?

  private

  def current_user_token
    session[:access_token]
  end

  def logged_in?
    current_user_token.present?
  end

  def require_login
    unless logged_in?
      flash[:alert] = "You must be logged in to access this page."
      redirect_to login_path
    end
  end

  def backend_service
    @backend_service ||= BackendService.new(current_user_token)
  end
end
